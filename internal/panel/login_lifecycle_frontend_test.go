package panel

import (
	"os/exec"
	"testing"
)

// Delayed responses and close timers must belong to the dialog that created them.
// All requests and timers are controlled locally; no browser or account is used.
func TestAppJSLoginFlowIsolation(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	script := `
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const src = fs.readFileSync(process.argv[1], 'utf8');
const start = src.indexOf('let importPending = null;');
const end = src.indexOf("$('btnCloseAdd').onclick", start);
assert.ok(start >= 0 && end > start);
const deferred = () => {
  let resolve, reject;
  const promise = new Promise((ok, fail) => { resolve = ok; reject = fail; });
  return { promise, resolve, reject };
};
function harness() {
  const els = new Map(), intervals = new Map(), timeouts = new Map();
  let nextTimer = 0;
  const h = { intervals, timeouts, calls: [], apiImpl: async () => ({}) };
  h.el = id => {
    if (!els.has(id)) {
      const classes = new Set();
      els.set(id, { value: '', hidden: true, textContent: '', innerHTML: '',
        classList: { add: x => classes.add(x), remove: x => classes.delete(x), contains: x => classes.has(x) } });
    }
    return els.get(id);
  };
  const ctx = {
    AbortController, Date, encodeURIComponent,
    $: h.el,
    document: { querySelector: () => ({value:'cn'}), querySelectorAll: () => [] },
    loginState: null, loginTimer: null, loginStartAt: 0, proxyData: null,
    fillAddProxyOptions() {}, invalidatePackages() {}, loadOverview() {},
    remarkText: (_, name) => name, qrMatrix: () => [[true]], qrSVG: () => '<svg />',
    setInterval: fn => { const id = ++nextTimer; intervals.set(id, fn); return id; },
    clearInterval: id => intervals.delete(id),
    setTimeout: fn => { const id = ++nextTimer; timeouts.set(id, fn); return id; },
    clearTimeout: id => timeouts.delete(id),
    api: (path, opts = {}) => {
      h.calls.push({path, signal:opts.signal});
      return path === 'proxies' ? Promise.resolve({}) : h.apiImpl(path, opts);
    },
  };
  vm.createContext(ctx);
  vm.runInContext(src.slice(start, end) + '\nthis.getFlow = () => loginFlow;', ctx);
  h.ctx = ctx;
  h.begin = async state => {
    h.apiImpl = async () => ({state, url:'https://login.example.test/', proxy:'direct'});
    ctx.openAdd();
    await ctx.startAddLogin();
  };
  return h;
}
(async () => {
  for (const fail of [false, true]) {
    const h = harness(), old = deferred();
    h.ctx.openAdd();
    h.apiImpl = () => old.promise;
    const request = h.ctx.startAddLogin();
    const oldFlow = h.ctx.getFlow();
    h.ctx.closeAdd();
    assert.equal(oldFlow.controller.signal.aborted, true);
    await h.begin('new-start');
    const timer = h.ctx.loginTimer;
    if (fail) old.reject(new Error('old start failed'));
    else old.resolve({state:'old-start', url:'https://old.example.test/'});
    await request;
    assert.equal(h.ctx.loginState, 'new-start');
    assert.equal(h.ctx.loginTimer, timer);
    assert.equal(h.intervals.size, 1);
    assert.equal(h.el('addErr').hidden, true);
  }
  for (const outcome of ['success', 'fatal', 'error']) {
    const h = harness(), old = deferred();
    await h.begin('old-poll');
    h.apiImpl = () => old.promise;
    const request = h.ctx.pollLogin();
    h.ctx.closeAdd();
    await h.begin('new-poll');
    const timer = h.ctx.loginTimer;
    if (outcome === 'error') old.reject(Object.assign(new Error('gone'), {status:410}));
    else old.resolve(outcome === 'fatal' ? {fatal:true, message:'old rejection'} : {done:true, uid:'old-user'});
    await request;
    assert.equal(h.ctx.loginState, 'new-poll');
    assert.equal(h.ctx.loginTimer, timer);
    assert.equal(h.el('addErr').hidden, true);
    assert.equal(h.el('addDone').hidden, true);
    assert.equal(h.timeouts.size, 0);
  }
  {
    const h = harness(), response = deferred();
    await h.begin('single-poll');
    let calls = 0;
    h.apiImpl = () => { calls++; return response.promise; };
    const first = h.ctx.pollLogin();
    await h.ctx.pollLogin();
    assert.equal(calls, 1, 'overlapping ticks must not send another request');
    response.resolve({done:false});
    await first;
    await h.ctx.pollLogin();
    assert.equal(calls, 2, 'a completed pending request permits the next tick');
  }
  {
    const h = harness();
    await h.begin('completed');
    h.apiImpl = async () => ({done:true, uid:'test-user', credits:0});
    await h.ctx.pollLogin();
    const oldClose = [...h.timeouts.values()][0];
    assert.equal(typeof oldClose, 'function');
    const calls = h.calls.length;
    await h.ctx.pollLogin();
    assert.equal(h.calls.length, calls, 'a completed flow must stop polling');
    h.ctx.closeAdd();
    assert.equal(h.timeouts.size, 0);
    await h.begin('next-dialog');
    oldClose();
    assert.equal(h.ctx.loginState, 'next-dialog');
    assert.equal(h.el('addVeil').classList.contains('on'), true);
  }
})().catch(err => { console.error(err); process.exitCode = 1; });
`
	if out, err := exec.Command(node, "-e", script, "app.js").CombinedOutput(); err != nil {
		t.Fatalf("login lifecycle: %v\n%s", err, out)
	}
}
