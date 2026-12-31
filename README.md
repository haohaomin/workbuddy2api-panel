<p align="center">
  <img src="https://raw.githubusercontent.com/DGZSbot/ai-icon/refs/heads/main/WorkBuddy.png" alt="WorkBuddy2API" width="120">
</p>

<h1 align="center">WorkBuddy2API Panel++</h1>

<p align="center">
  <b>把腾讯 WorkBuddy / CodeBuddy 账号变成 OpenAI 兼容 API 的多账号网关 · 附 Web 管理面板</b><br>
  Web 面板 · OAuth 浏览器登录 · 账号池轮转 · 工具与视觉 · 联网检索 · 定时任务 · 流式 / 非流式<br>
  <b>同步上游功能更新 · macOS 桌面应用 · 一键更新与回滚 · 公网部署</b>
</p>

<p align="center">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.26.10-00ADD8?logo=go&logoColor=white&style=flat-square">
  <img alt="API" src="https://img.shields.io/badge/API-OpenAI%20%7C%20Anthropic-412991?style=flat-square">
  <img alt="Deploy" src="https://img.shields.io/badge/Deploy-macOS_App%20%7C%20Binary%20%7C%20Docker-2496ED?style=flat-square">
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/License-MIT-green?style=flat-square"></a>
</p>

---

基于 [misakano7545/workbuddy2api-panel](https://github.com/misakano7545/workbuddy2api-panel) 的个人增强分支：**持续同步上游全部功能更新，并在此基础上扩充个人功能**，包括 macOS 桌面应用、一键更新和服务器部署。

WorkBuddy2API 将 WorkBuddy / CodeBuddy 账号接入自托管网关，提供 OpenAI 与 Anthropic 兼容接口。上游的 Web 面板、账号池、协议适配及后续功能与修复持续合入；本仓的个人扩展在同步时保留。构建发布、更新源和项目说明由本仓独立维护。

[下载安装包](https://github.com/haohaomin/workbuddy2api-panel/releases/latest) · [服务器部署](deploy/public-gateway/README.md) · [Docker 网页更新](scripts/docker-updater/README.md) · [反馈问题](https://github.com/haohaomin/workbuddy2api-panel/issues)

## 与直接上游的区别

以下列出在直接上游 `misakano7545/workbuddy2api-panel` 基础上增加的个人功能。同步上游功能与修复是本仓的维护原则；“同步”不代表两仓的发布流程、版本号和更新源相同。

| 本仓增量 | 具体变化 |
| --- | --- |
| **macOS 原生 App** | 提供 Apple 芯片和 Intel 的 DMG。保留控制窗口，支持启动 / 停止服务、打开面板、查看日志和退出应用。 |
| **桌面一键更新** | 检查新版、下载校验、替换 App 并重启；启动失败时尝试回滚，保留用户数据。支持清除旧版应用备份。 |
| **按部署方式更新** | Web 面板区分桌面应用、独立二进制和容器部署，显示对应更新能力与操作提示。独立二进制更新增加启动就绪校验。 |
| **Docker 网页更新器** | 可选的宿主机更新服务，只重建指定的 WorkBuddy 容器；校验新容器、失败时尝试恢复旧镜像。更新成功后清理更早的镜像备份，并保留上一版用于回滚。需要一次性安装。 |
| **自动构建发布** | 推送 `main` 后自动构建并发布 Windows / Linux 安装包、macOS DMG 与更新包；GHCR 工作流独立发布多架构镜像。使用上海时间版本号。 |
| **公网部署模板** | 提供 WorkBuddy + New API + PostgreSQL + Redis + Caddy 的 Compose 模板，覆盖配置迁移、HTTPS、用户 API Key 分发、用量管理和备份。 |

Web 管理面板、浏览器登录、多账号调度、模型管理、工具与视觉请求适配、签到和任务排程等是与上游共有的基础能力，不作为本仓独有功能重复列举。模型可用性和能力仍取决于账号及上游服务。

**本仓的安装包、更新清单和 WorkBuddy 容器镜像均来自 `haohaomin/workbuddy2api-panel`。** Go module / import 保留上游路径，不影响更新来源。

## 安装与使用

### macOS 桌面应用

1. 在 [Releases](https://github.com/haohaomin/workbuddy2api-panel/releases/latest) 下载以 `darwin-arm64.dmg`（Apple 芯片）或 `darwin-amd64.dmg`（Intel）结尾的安装包。
2. 将 `WorkBuddy2API.app` 拖入「应用程序」并打开。应用启动本地服务，点击「打开面板」管理账号。
3. 在面板中选择「添加账号」，完成浏览器授权，再为客户端配置 API 地址和密钥。

- 「停止服务」保留窗口，之后可再次启动。
- 关闭窗口或退出应用，会停止由本应用启动的服务；最小化不停止服务。
- 在控制窗口中「检查更新 → 更新并重启」。自动检查只提示新版，不自动安装。
- 「清除备份」仅删除更新留下的旧 App，不删除账号和配置。

数据保存在 `~/Library/Application Support/WorkBuddy2API/`，更新 App 会保留该目录。当前应用采用 ad-hoc 签名，未进行 Apple 公证；遇到系统拦截时，先核对下载来源，再通过 macOS 系统设置处理。

### Windows / Linux

从 [Releases](https://github.com/haohaomin/workbuddy2api-panel/releases/latest) 下载 Windows 安装包或绿色 ZIP。安装包是 per-user 安装，不需要管理员权限；绿色 ZIP 适合便携运行。Windows 新安装会把配置、账号和运行数据放在 `%LOCALAPPDATA%\WorkBuddy2API\`；如果当前目录已有 `config.json`，则继续使用当前目录，兼容旧部署。

安装包文件名为 `WorkBuddy2API-Setup-windows-amd64.exe` 或 `WorkBuddy2API-Setup-windows-arm64.exe`。安装、升级和卸载不会主动删除 `config.json`、`auths/` 或 `data/`；如需彻底清理，请在确认备份后手动删除 `%LOCALAPPDATA%\WorkBuddy2API\`。

```powershell
# Windows
.\wb2api.exe
```

```bash
# Linux
chmod +x ./wb2api
./wb2api
```

首次运行会生成 `config.json` 和随机 `api_key`。打开 `http://127.0.0.1:7863/panel/`，使用该密钥登录并添加账号。也可以显式指定配置文件：`wb2api.exe -config D:\WorkBuddy2API\config.json`。Windows 安装版不需要管理员权限即可更新用户目录中的程序。

Windows 版启动后常驻系统托盘，可打开面板、查看积分摘要或退出。发布包使用 GUI 子系统，双击不弹出控制台；启动日志保存在 `%LOCALAPPDATA%\WorkBuddy2API\wb2api-日期.log`，保留最近 7 天。`WB2A_NO_BROWSER=1` 关闭启动时自动打开浏览器，托盘手动打开仍可用；`WB2A_CONSOLE=1` 可保留自行构建控制台版的控制台输出。账号、配置和数据继续使用本仓原有路径。

### Windows 常驻运行

如需开机启动和异常退出后重启，可用 NSSM / WinSW 管理服务，或使用 Windows 任务计划程序。程序本身没有内置 Windows 服务安装命令。

设置时指定 `wb2api.exe` 的绝对路径，并通过 `-config` 指定已有配置文件。Windows 安装版默认使用当前用户的 `%LOCALAPPDATA%\WorkBuddy2API\`；服务账户可能不同，显式配置路径可以避免误建另一套配置。服务账户需要能够读写配置、账号及数据目录。

任务计划程序需关闭执行时长限制；其失败重启策略不能保证正常退出后重新启动。需要任何退出都重新启动时，使用服务管理器配置重启策略。升级时先停止常驻项，按原部署方式更换程序再启动，检查 `/healthz` 和面板版本，并确认只有一个服务进程占用端口。

### Docker / 公网部署

WorkBuddy 镜像：

```text
ghcr.io/haohaomin/workbuddy2api-panel:latest
```

支持 `linux/amd64` 与 `linux/arm64`。生产部署建议固定已验收的镜像版本或 digest。

**部署或更新前请检查 API Key。** 容器默认监听所有网卡，即使宿主机只映射到本地端口，服务也会拒绝使用空密钥或示例值 `test_key` 启动和保存配置。在挂载的 `config.json` 中设置独立的 `api_key`，根目录的 `docker-compose.yml` 也支持从 `.env` 传入 `WB2A_API_KEY`，非空时优先使用环境变量。更换后同步更新客户端和网关配置。

**第一次部署注意：容器能运行，不代表已开启网页更新。** 只拉取镜像或完成公网部署模板，默认仍通过 Compose 更新。想在网页点击更新，必须再完成 [宿主机更新器的一次性安装和验收](scripts/docker-updater/README.md)。之后在 **WorkBuddy 面板 → 配置 → 版本与更新** 操作；不是 New API 的管理页面。

- **公网入口、用户 Key 和用量管理**：按 [部署指南](deploy/public-gateway/README.md) 配置 New API 与 Caddy。WorkBuddy 保持在私网，由 New API 向用户分发独立令牌。
- **从网页更新 Docker 服务**：按 [Docker 网页更新器指南](scripts/docker-updater/README.md) 安装宿主机服务。仅支持手动触发，不执行每日定时安装；更新期间会短暂中断，失败时尝试镜像回滚。
- **已有容器部署**：保留原配置、账号和数据挂载，先备份再更新。不要用删除数据卷的方式升级。

### 客户端连接

| 配置项 | 本地默认值 |
| --- | --- |
| Web 管理面板 | `http://127.0.0.1:7863/panel/` |
| OpenAI 兼容 Base URL | `http://127.0.0.1:7863/v1` |
| Anthropic 兼容 Base URL | `http://127.0.0.1:7863`（客户端自行追加 `/v1/messages`） |
| API Key | `config.json` 中的 `api_key` |
| 模型 | 从面板或 `GET /v1/models` 获取真实 ID，保留 `cn:` / `global:` 等前缀 |

支持 `POST /v1/chat/completions`、`POST /v1/responses` 和 `POST /v1/messages`。客户端若自动补 `/v1`，填写根地址即可。

面板「客户端接入」页可为 Claude Code、Codex CLI、OpenCode 等生成配置片段，由用户复制或下载后并入客户端配置，不会直接修改客户端文件。Codex 原生模型目录使用 `GET /codex/models`。

Responses 支持 `store:true` 和 `previous_response_id` 续接，以及查询、取消和删除已存响应。状态只保存在当前进程内，重启后丢失，不跨实例共享；默认不保存，无 WebSocket 传输。可选 `server.pseudo_stream:true` 会先聚合完整回答再输出 SSE，适合需要完整结果再交付的客户端，但会增加首字等待时间。

`panel.path` 可自定义面板入口（默认 `/panel`，重启生效），根路径不再自动跳转。修改后使用新路径访问，反向代理也需同步调整；API 地址和 `/healthz` 不变。

通过 New API 访问时，使用公网网关地址及 New API 为用户创建的令牌。**WorkBuddy 内部密钥同时用于管理接口，不应分发给普通用户。**

### 模型名与域前缀

请求里的 `model` 可带 `cn:` / `global:` 前缀（`cn:deepseek-v4.1-flash` / `global:deepseek-v4.1-flash`），它是**网关侧的选号协议**，出站前剥掉、上游只认裸名。**未配置模型映射时，不带前缀默认走 cn 域**；`/v1/models` 的条目全部带 `cn:` / `global:` 前缀，没有裸名条目（issue #320）。

两个域是不同站点，模型目录、免费窗口、积分各自独立，同名模型的价格也可能不同。实际倍率以面板当前目录为准，跨域调用需显式指定前缀或模型映射。

客户端只肯发裸名、又想让它走别的域：用 `models.aliases` 配一条映射（面板「模型映射」是同一份配置，键不带前缀＝两域都生效，保存即热生效）：

```
deepseek-v4.1-flash=global:deepseek-v4.1-flash
```

模型别名只指定一个目标。未配置备用模型时，直接使用 `global:` 前缀不会自动回落到国内版。若只是该域账号的在途名额全满，会返回 `429 pool_busy` 和 `Retry-After: 5`。

#### 选择备用模型

打开面板「模型限流映射」，在目标行的「全满后兜底」列点击「添加备用模型」，从下拉菜单选择区域和模型。弹窗中可继续添加或调整顺序，点击「保存」后生效。最多按顺序尝试 4 个不同的备用模型。

例如，主模型为 `cn:deepseek-v4.1-flash` 时，可以选国际版 `global:deepseek-v4.1-flash`。同区域的当前模型和已添加项会置灰。手动输入不带前缀的模型名会沿用该策略的区域，按倍率自动选择也只在本区域内进行。

**跨区前请确认数据和费用要求。** 显式指定另一区域后，发生切换时请求内容会发送至目标区域，使用该区域的账号、配额和计费倍率。目标区域需要已启用且有可用账号。

`models.routes` 提供有序模型路由规则，可将裸模型名固定到指定域。`session_sticky.smart_ttl` 默认开启，根据按模型统计的缓存有效期调整会话粘性 TTL；可关闭自动调整或通过 `session_sticky.model_ttl` 手动覆盖。

### 账号调度与积分管理

账号池支持多选、批量暂停与恢复选号，记住鉴权状态筛选；积分到期分布按账号和剩余天数展示。可用、已暂停和已禁用账号分别统计，禁用账号的冻结积分不计入可用汇总。

- `pool.daily_credit_limit`：每账号每日积分预算，默认 `0` 关闭。
- `pool.reserve_credits_by_uid`：按账号覆盖保留积分阈值；`pool.reserve_credits_soft` 只阻止新会话，允许已有会话继续，默认关闭。
- `pool.prefer_expiring` 默认开启。普通加权轮转会综合考虑到期时间和当天还需消耗的积分，达到当日目标后恢复普通权重。
- `pool.expiring_today_first` 默认关闭。开启后，优先将新会话分配给即将到期的账号。`pool.expiring_first_days` 可设 1–7 天，未指定时为 7 天。`pool.expiring_first_min_total` 默认要求窗口内至少有 100 积分才入选。选中后会持续使用到窗口内的积分耗尽或账号不可用，期间可用到保留积分，仍受每日预算等限制。
- 已绑定的会话默认沿用原账号。开启 `pool.expiring_first_bypass_sticky` 后，临期优先路由也会切换已有会话，可能降低缓存命中率。
- 模型规则可按 N 日内积分到期同步挂入或摘除账号；告警支持积分到期提醒与额度池使用率阈值。

到期桶分布在两次余额刷新之间是本地近似，实际积分以刷新后的上游返回为准。用量页增加会话成本和吐字速率统计，数字单位可切换英文或中文。

用量页按内置的 DeepSeek 价格表估算等价费用，支持按模型查看和折算每亿 Token 成本。折算结果仅供参考。`GET /status` 的 `credits.today_used` 和 `credits.today_used_by_realm` 分别返回服务器本地当日合计和分区域消耗，只统计请求中实际返回的积分用量。

## 🎬 媒体生成：生图 / 改图 / 出视频 / MCP

网关除了对话，还把 WorkBuddy 的**媒体模型**包成 OpenAI 形态的 HTTP 接口，并额外给出一个 **MCP（Model Context Protocol）** 端点——Claude Code / Codex / Cursor / DeepSeekRuntime（DSH）这类 agent 配一行就能拿到「出图 / 出视频」工具，不必自己实现一遍鉴权、轮询和记账。

### 接口一览

| 方法 | 路径 | 用途 |
|---|---|---|
| POST | `/v1/images/generations` | 文生图 |
| POST | `/v1/images/edits` | 改图 / 图生图；`image` 可传公网 URL、`data:` URL 或 multipart 文件 |
| POST | `/v1/videos` | 提交视频任务（OpenAI Videos 资源的路径，等价于下一行）。缺省秒回 `task_id`（异步，客户端自己轮询）；`wait=true` 才阻塞到出片后回 200 |
| POST | `/v1/videos/generations` | 同上 |
| GET | `/v1/videos/{task_id}` | 查任务（`queued` / `in_progress` / `completed` / `failed`） |
| GET | `/v1/videos/{task_id}/content` | 取成品字节（流式转发签名直链，不落盘；任务没出片回 409） |
| POST | `/v1/videos/tasks` | 查任务，body `{"task_id":"..."}`（给不方便用路径参数的客户端） |
| POST | `/v1/images/strip-watermark` | 裁掉底部纯白留白（顺带去水印），默认关闭；见「去水印」 |
| POST | `/mcp` | MCP（JSON-RPC 2.0，Streamable HTTP 形态），见下 |

视频回执按 OpenAI Videos 的 Video 资源出（`object:"video"`、`status` 四态、`seconds` 是字符串、`progress` 只有 0/100、`error` 是 `{code,message}` 对象），另带 `data[].url` / `videos[].url` / `usage.credit` 这几个自解释字段。OpenAI 的 Videos API 本身已于 2026-09-24 关停，这里对齐的是它还留在各家 SDK 里的形状。图片侧 `response_format:"b64_json"` 由网关取直链后转 base64（上游无视该参数）；`n>1` 直接回 400 —— 上游一次只出一张，宁可拒绝也不静默少给。

模型名照旧带域前缀：`cn:hunyuan-image-alpha`、`cn:hunyuan-image-alpha-edit`、`cn:minimax-video-h3`、`cn:kling-video-v3`。`/v1/models` 会把媒体模型单列并带 `image_generation` / `video_generation` 标记（`modalities.output` 分别是 `["image"]` / `["video"]`）；没配 `model` 时生图用 `cn:hunyuan-image-alpha`、生视频用 `cn:minimax-video-h3`。

### 生图 / 改图

```bash
curl -s http://127.0.0.1:7863/v1/images/generations \
  -H "Authorization: Bearer $WB2API_KEY" -H 'Content-Type: application/json' \
  -d '{"prompt":"一只戴礼帽的柴犬，像素风","size":"1024x1024"}'

# 改图：image 支持公网 URL / data: URL / multipart 文件
curl -s http://127.0.0.1:7863/v1/images/edits \
  -H "Authorization: Bearer $WB2API_KEY" -H 'Content-Type: application/json' \
  -d '{"model":"cn:hunyuan-image-alpha-edit","prompt":"把背景换成星空","image":"https://…/in.png"}'
```

回执**原样透传**上游（`{created, data:[{url}], usage:{credit, …}}`），网关不转存字节——图是签名直链，约 24h 有效，要长期保存请自行落盘。实测 5.71 积分/张（`cn:hunyuan-image-alpha`）。

> 改图的输入图必须是上游**取得到**的地址。拿「刚生成的那张图的签名直链」直接回投给改图接口，实测上游会回 `invoke model error`（它取不到/不认那个 URL）；用 `data:` URL 或自己可控的公网地址最稳。

### 出视频（异步任务）

```bash
# 提交（不等待）
curl -s http://127.0.0.1:7863/v1/videos/generations \
  -H "Authorization: Bearer $WB2API_KEY" -H 'Content-Type: application/json' \
  -d '{"prompt":"一杯热咖啡，热气缓缓上升","seconds":4,"wait":false}'
# → {"id":"1312831544-WandVideo-…","object":"video","task_id":"…","status":"queued", …}

# 查（GET 不阻塞：立刻回当前状态；status=completed 时 data[].url 就是成品）
curl -s http://127.0.0.1:7863/v1/videos/1312831544-WandVideo-… \
  -H "Authorization: Bearer $WB2API_KEY"

# 需要同步等待时显式指定，并给足请求预算
curl -s http://127.0.0.1:7863/v1/videos/generations \
  -H "Authorization: Bearer $WB2API_KEY" -H 'Content-Type: application/json' \
  -d '{"prompt":"一杯热咖啡，热气缓缓上升","seconds":4,"wait":true,"timeout_seconds":900}'
```

请求参数：`prompt`（必填）、`model`、`seconds`（实测 4-15）、`resolution`、`aspect_ratio`（`16:9` / `9:16` / `1:1`）、`negative_prompt`、`enable_audio`（默认 `true`）、`watermark`（默认 `true`）、`image`（图生视频，公网/签名 URL）、`last_image`（尾帧）、`reference_images` / `reference_videos` / `reference_audios`（参考素材，`["url", …]` 或上游原形 `[{"image_url": …}]` 都收，网关补成上游的对象数组）、`wait`（缺省 `false`，异步秒回 `task_id`；`true` 才同步等到出片）、`timeout_seconds`（同步等待上限，配合 `wait:true` 生效：缺省 900，封顶 1800）。除 `wait` / `timeout_seconds` 与三个 `reference_*` 的形状转换外，都原样交给上游。

回执（出片后）：

```json
{"id":"…","object":"video","task_id":"…","status":"completed","model":"cn:minimax-video-h3",
 "created_at":1793801279,"completed_at":1793801403,"size":"768P","seconds":4,
 "data":[{"url":"https://aigc-output-video-….cos.ap-guangzhou.myqcloud.com/….mp4?q-signature=…"}],
 "videos":[{"url":"…"}],
 "usage":{"credit":57.14,"output_video_tokens":200000,"output_video_duration":4,"output_video_coefficient":1},
 "hint":"视频地址是签名直链（约 12 小时有效）；需要长期保存请自行落盘。"}
```

实测口径（2026-11-04，CN 池）：

| 模型 | 请求 | 实际扣费 | 出片耗时 | 回执 size |
|---|---|---|---|---|
| `cn:minimax-video-h3` | 4s / 16:9 / 有声 | 57.14 | ≈124s | `768P` |
| `cn:minimax-video-h3` | 4s 图生视频 | 57.14 | ≈124s | `768P` |
| `cn:kling-video-v3` | 4s（实际出 5s） | 102.86 | ≈473s | 不回该字段 |

几个必须知道的坑：

- **上游不校验 `aspect_ratio` / `resolution`**：`4:3`、`999x999` 都能提交成功并正常出片。网关同样不假装校验（只把合法值写进文档），免得把上游未来支持的比例挡在外面。
- **上游 `usage` 只回一次**：第一次查到 `completed` 时回，之后重复查询没有 `usage`（kling 连 `size` 都不回）。网关在任务台账里缓存这次用量，重复查询照样能拿到 `credit` / `size` / `seconds`。
- **计费只记一次**：提交不扣钱，出片完成那一刻按 `usage.credit` 记一次（任务台账里的「已记账」标记 + 同步/异步两条路径共用同一把锁），重复查询、并发查询都不会重复记账。
- **任务是账号级可见**：上游任务只对提交它的账号可见，账号结构里没有数字租户 id 可以反推，所以网关自己维护「task → 账号」台账；**台账在进程内存里**，重启后查询会退化成逐个账号试、命中即收养（此时若上游不再回 `usage`，这次查询就不带积分明细，但也不会重复扣费）。
- **kling 慢一个量级**：REST 视频提交缺省异步，客户端拿到 `task_id` 后轮询；需要同步时显式 `wait=true`。MCP 的 `generate_video` 仍默认阻塞，显式 `wait=false` 才秒回任务号。

### 生 3D（异步任务，默认关闭）

打开 `features.three_d_enabled` 后可用 `/v1/3d/generations`、`/v1/3d/tasks` 和 MCP 的 `generate_3d` / `get_3d_task`。网关默认用提交账号的 OAuth access token 调官方 `/v2/api-keys` 自动签发短时 `ck_t_` 云凭证，也可用 `features.three_d_temp_tokens` 按账号（或 `"*"`）手工覆盖；静态 `ck_` / `pt_` 账号无法自动签发。关闭时返回 `403 three_d_disabled`，无凭证时返回 `503 three_d_credential_missing`。任务台账驻留内存，重启后查询会有限探测并可能缺少之前的用量明细。

### MCP 端点（`POST /mcp`）

MCP 端点走 **Streamable HTTP** 的纯 POST 形态（不提供 SSE 流、不维护 session）：客户端发一条 JSON-RPC 就回一条 JSON-RPC。鉴权与 REST 相同（`Authorization: Bearer <api_key>`）；`GET /mcp` 回 405 + `Allow: POST`（客户端据此退回纯 POST）。

```bash
curl -s http://127.0.0.1:7863/mcp \
  -H "Authorization: Bearer $WB2API_KEY" -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"c","version":"0"}}}'
```

工具（5 个）：

| 工具 | 说明 |
|---|---|
| `list_generation_models` | 列可用的生图 / 出视频模型（读目录旁路缓存，不打上游），带计费与直链时效说明 |
| `generate_image` | 文生图，参数 `prompt`（必填）、`model`、`size`、`quality`、`n`；同步回 URL |
| `edit_image` | 改图，参数 `prompt`（必填）、`image`（URL 或 `data:` URL，必填）、`model` |
| `generate_video` | 出视频，参数 `prompt`（必填）、`model`、`seconds`、`resolution`、`aspect_ratio`、`negative_prompt`、`enable_audio`、`image`、`last_image`、`reference_images`、`reference_videos`、`reference_audios`（参考素材 URL 数组）、`wait`（缺省 `true`） |
| `get_video_task` | 查任务 / 收片，参数 `task_id` |

参考素材由上游服务直接下载，URL 必须能被上游访问；本机能打开并不代表上游可达。参考图、视频和音频均可通过对应的 `reference_*` 参数传入。

客户端配置（Claude Code / DSH / 任何支持 HTTP MCP 的宿主）：

```json
{"mcpServers":{"wb2api":{"type":"http","url":"http://127.0.0.1:7863/mcp",
  "headers":{"Authorization":"Bearer <api_key>"}}}}
```

约定：**工具执行失败**（上游 4xx/5xx、任务 failed）回 `result.isError=true` + 上游原话进 `content[0].text`，让模型自己读到「时长只支持 4-15 秒」这类可行动信息；**参数不合法**（缺 `prompt` / 缺 `task_id` / 未知工具）才走 JSON-RPC `-32602`。工具调用内部直接复用网关自己的 HTTP handler（`httptest` 形态），所以换号、错误策略、记账、请求日志与 REST 完全同一条路径——不会出现「REST 记了账、MCP 漏了账」这种分叉。

### 去水印（可选，默认关闭）

成品右下角有「AI生成 / WORKBUDD>.」水印。它是**白色半透明**、锚在右下角（距右边 / 下边各约 10px）：1024 / 1536 边长档量出来固定 **111×51px**，1344×1792 档约 126×80px，**不随画布缩放**。

两条路，按需选：

1. **白底上它本来就不显眼**——纯白区像素均值 255.0 / 标准差 0.1，成品最终排在白底上时肉眼看不出来，可以不处理。
2. **要彻底去干净就裁**：让画面底部真有一条纯白留白，再把这条留白整条裁掉，水印必然一起消失（水印最高约 80px，留白 ≥ 90px 才安全）。

模型不总肯留白（实测：杯子 38.5%、猫 31.2%、深色木桌那张只有 1.0%），所以稳的打法是两步：

```bash
# 1) 生成时直接要留白（不给白边就补一刀）
curl -s http://127.0.0.1:7863/v1/images/generations   -H "Authorization: Bearer $KEY" -H "Content-Type: application/json"   -d '{"model":"cn:hunyuan-image-alpha","size":"1024x1536",
       "prompt":"……；画面最下方三分之一是完全纯白留白，不要有任何物体、阴影、反光、文字"}'

# 留白不够？用改图补一条白边（约 5.71 credit）
curl -s http://127.0.0.1:7863/v1/images/edits   -H "Authorization: Bearer $KEY"   -F image=@photo.png   -F 'prompt=把图片最下方约三分之一区域涂成纯白色（#FFFFFF）空白留白，不要改变上方画面'

# 2) 裁掉留白（本地解码裁剪，不扣积分）
curl -s http://127.0.0.1:7863/v1/images/strip-watermark   -H "Authorization: Bearer $KEY" -H "Content-Type: application/json"   -d '{"image":"https://….myqcloud.com/….png","min_blank_px":90}'
```

回执（`data_url` 是裁好的图，`return:"meta"` 时只回数字不返回图）：

```json
{
  "object": "image.strip",
  "width": 1024, "height": 1536, "out_width": 1024, "out_height": 944,
  "boundary": 944, "blank_px": 592, "blank_ratio": 0.385, "blank_lum": 254.4,
  "min_blank": 90, "white_lum": 248, "safe": true, "format": "png",
  "data_url": "data:image/png;base64,…",
  "usage": {"credit": 0, "hint": "本地后处理，不消耗上游积分"}
}
```

参数：`image`（必填：上游产物域 URL / `data:` URL / 裸 base64）、`min_blank_px`（默认 90）、`keep_blank`（裁完在内容下方留几像素白边，默认 0）、`format`（`png` / `jpeg`，省略跟随输入）、`quality`（JPEG 默认 92）、`return`（`data_url` 默认；`meta` 只回数字，适合先校验留白够不够）。

留白不够时回 **422 `no_blank_strip`**，`gateway_hint` 里带实测数字和下一步（先 `edit_image` 涂白）。MCP 侧同名工具 `strip_watermark`，回 MCP `image` content（base64）+ 文本元数据。

开关 `features.watermark_strip_enabled`（默认 `false`，面板保存后热生效）：关着时端点回 **403 `watermark_strip_disabled`**，MCP 的 `strip_watermark` 也不出现在 `tools/list` 里，其它生成接口完全不受影响。默认关是因为它要把成品图回读、解码、再 base64 回传（1024×1536 PNG 约 2.5MB → base64 3.4MB），只在真要彻底去水印时划算。

边界：只裁「整条纯白留白」，不做 inpainting；`min_blank_px` 调小会切到画面内容；裁切会改画幅，介意就 `keep_blank` 少裁一点。图片地址只允许上游产物域（`.myqcloud.com`），防止被当成 SSRF 跳板。

## 搜索、嵌入与语音

这些接口使用与对话相同的 Bearer 鉴权。搜索、抓页、嵌入和音频请求也会进入请求台账。

| 路径（POST） | 用途与边界 |
| --- | --- |
| `/v1/search`、`/v1/fetch` | 联网检索与网页正文抓取；检索可用 `deep:true` 请求带引用的综述。 |
| `/v1/tools/search`、`/v1/tools/fetch` | DeepSeek 兼容别名，不依赖客户端 User-Agent。`need_content`、`ori_question`、`localization` 当前被忽略；需要检索正文时使用 `deep:true`。 |
| `/v1/embeddings` | OpenAI 兼容嵌入，使用 `model:"bge-m3"`；此模型不在对话模型目录中。`features.embeddings_enabled` 默认关闭；单条输入过大时返回 `400 input_too_large`，请求体超过 8 MiB 时返回 `413 payload_too_large`，两者都不换号、不处罚账号。 |
| `/v1/audio/speech` | 语音合成，JSON 传入 `input`。输出支持 `wav`（默认）或 `pcm`，24kHz 单声道；省略 `voice` 使用 `f191_female_cn_tts2.5_flash`，不支持 OpenAI 的 `alloy` 等音色。`features.tts_enabled` 默认关闭。 |
| `/v1/audio/transcriptions` | 语音识别，multipart 上传 `file` 或 `audio`，音频不超过 3MB，使用 WAV/WebM 等带容器头的格式。`response_format` 支持 `json`（默认）和 `text`。`features.asr_enabled` 默认关闭。 |

嵌入和语音开关在面板配置中保存后热生效；关闭时端点返回 403。语音不在 `/v1/models` 目录中；上游已报告跑通 TTS→ASR 闭环，实际可用性仍取决于账号与服务端。

## 入站安全与模型限流

品牌词改写默认仅作用于 `system` / `developer` 身份消息（`features.sanitize_brand_scope: "identity"`），保留用户、助手及工具消息中的品牌词原文。已有配置若显式设为 `"all"`，仍沿用全角色改写；可在面板切换为 `identity`。配置文件支持 UTF-8 BOM。

可选 `features.redact_enabled` 在发送 prompt 前将匹配的敏感内容替换为占位符，并在响应中还原，默认关闭；自定义词表和例外使用 `redact_words`、`redact_allow`。`features.hosted_web_search_enabled` 控制网关托管的联网搜索，默认开启。

账号都因在途请求占满而暂时不可选时，接口返回 `429 pool_busy` 和 `Retry-After: 5`，供客户端等待后重试。代理池默认探测超时为 30 秒，启动预热会先等待一轮代理探测；没有可用代理时，诊断信息会区分未探测、已禁用和不健康节点。

`security.ip_blacklist` 接受一条一个 IP 或 CIDR，面板保存后热生效。命中请求在鉴权和请求日志之前返回 `403 ip_blocked`，不选号、不处罚账号；`/healthz` 与 `/panel/` 保留用于探活和管理。反代部署只有在网关与 Caddy/Docker 处于同机或同私网时才会信任 `X-Forwarded-For` 首段，否则按 TCP 对端地址判断。

打开模型限流映射后，面板的「模型限流映射」页会按域、模型和账号显示 token/积分窗口额度，支持自定义命中动作（暂停或沿降级链改用其他模型）、预览和导出。策略保存在 `model_limits.json`，与 `state_file` 同目录；限流是网关本地策略，命中后重复请求同一模型仍会失败，直到窗口滚动或管理员调整策略。

可选的 `pool.model_quota_skip_percent` 会读取上游流式末帧的 `usage.quota`，在免费或促销模型的 24 小时窗口已用百分比达到阈值时，提前把该账号与模型停车到 `reset_at`，避免先撞一次 6004。默认值 `0` 关闭；启用后面板「模型锁」可见，窗口到期自动恢复。全池都停车时返回 `429 insufficient_quota` 并带 `gateway_hint: model_quota_window`。百分比为整数粒度，阈值以下仍可能接近耗尽；上游返回非空 `shared_models` 时只停车当前模型。

配置页另有可选的「主动额度扫描」：默认关闭，打开后会对账号近期实际用过的模型发送最小对话请求来刷新额度信息，因此可能产生上游调用或费用；可配置周期、每轮数量和模型白名单，面板也能手动触发一轮。模型目录会保留上游提供的上下文窗口信息，usage 统计会归并配置的模型别名；无法确认 usage 的响应不会伪装成零用量。

模型限流页支持「全局生效 / 仅观察」切换，分别展示本地额度、全满兜底和上游 6004 策略；账号级 token 配额会在选号前过滤，并可配置 `limit_order` 选择先换号或先换模型。模型规则还支持最低积分线。加权选号会参考成功请求的首字节延迟，让持续较慢的账号降低权重。

面板和 `/v1/models` 会列出上游声明的付费变体，并通过 `paid_variant_of` 标明对应的免费模型；付费变体不进入自动/预设降级链，需要客户端明确选择。

账号行的「不可续期」标记表示 refresh token 已被上游判死，当前 access token 过期后无法自动恢复；重新登录该账号可清除标记。模型规则页还会显示账号余额、积分到期分布和凭证倒计时，便于在选号前处理临期或不可续期账号。

## 登录代理与续写设置

`features.login_bind_proxy` 默认开启：添加账号时从代理池选择一个启用节点，优先健康节点；登录请求走该出口，账号保存后固定绑定到同一节点。没有启用节点或关闭此开关时登录走直连；有启用节点但都不健康时仍尝试代理，失败会报告代理错误。此开关保存后热生效。

面板账号池的「导出账号」按钮对应 `GET /panel/api/accounts/export`，需要面板鉴权，可导出含 access token / refresh token、分组和备注的 JSON 或 ZIP，也可按账号子集导出。导入支持逐项勾选和覆盖 / 跳过重复账号，覆盖时优先保留本地非空备注；写入前保存批次备份，可在面板整批回滚。暂停、禁用、冷却等运行态不随导出迁移，文件没有口令加密，请按敏感凭据保管。错误汇总支持按时间窗口、级别和问题域聚合，并在服务端确认已读。

账号备注与分组保存在服务端运行状态中，换浏览器后仍可见；账号池可把当前筛选结果导出为不含凭据的状态 CSV。每日任务历史按真实尝试写入 `data/task-history/`（随 `state_file` 目录移动），面板任务页可按账号或任务查看记录。

面板概况新增「今日救援」，展示 narration / toolonly / starved 的续写救援总次数，悬停可看分类；计数保存在进程内，跨天或重启后归零。`features.narration_enabled=false` 可关闭预告式收尾救援（默认开启，热生效）。每次救援会增加一次上游调用与上下文费用；自动续写指令使用「内部续写指令·非用户输入」中性前缀，既让模型能区分真实用户输入，又不暴露项目或网关名称。排查未触发的原因时，可设置 `WB2API_RESCUE_TRACE=1` 启用原因码日志。

`features.toolonly_enabled=false` 可单独关闭工具续写救援；声明 `SendToUser` 外发工具的 Agent 会话自动豁免合成续写。上游断流、显式中止和不完整工具参数会记录为失败或中断，避免 HTTP 200 已提交后仍误计成功。

代理池支持出口信息、地区分组及固定地区绑定，故障时只在同地区切换；也支持 `warp://` 节点。设备令牌可通过文件、按账号目录或内存 API 接入，配置可热生效；可选的官方 SDK 供给器默认关闭，需要自行提供 SDK 和兼容运行环境，安装包及 Docker 镜像不会附带这些组件。详见 [设备令牌接入说明](scripts/device-token/README.md)。

## 配置与数据

| 路径 | 用途 |
| --- | --- |
| `config.json` | 网关密钥、模型和调度等配置；字段参考 [配置示例](config.example.json) |
| `auths/` | 账号凭据，迁移与备份时保留 |
| `data/` | 运行状态、用量和历史记录；首次迁移可不带，旧历史不会转移 |

桌面 App 的上述路径位于应用数据目录；源码 / 二进制以启动工作目录和 `-config` 参数为准；Docker 以实际挂载为准。不要将凭据、实际配置或备份包提交到 Git。

## 发布与开发

- **版本号**：上海时间，例如 `v2026.10.30.1424` 表示 2026 年 10 月 30 日 14:24。与上游 `1.x` 独立，不按两者数字大小判断新旧。
- **发布触发**：推送 `main` 后由 GitHub Actions 自动打时间标签、测试、构建并创建 Release，无需手动改版本。仅修改 AutoBot 专用文件时按工作流规则跳过。
- **Docker 镜像**：由独立工作流发布，Release 完成不代表镜像已完成，部署前检查对应构建状态。
- **本地构建**：未注入发布版本时显示 `dev`。发布规则见 [AGENTS.md](AGENTS.md)。

源码运行需要符合 [go.mod](go.mod) 的 Go 工具链：

```bash
git clone https://github.com/haohaomin/workbuddy2api-panel.git
cd workbuddy2api-panel
go run ./cmd/server
```

macOS App 构建还需要 Xcode Command Line Tools：

```bash
bash scripts/macos/build-app.sh arm64  # Intel 使用 amd64
open dist/WorkBuddy2API.app
```

## 来源与许可

本仓直接基于 [misakano7545/workbuddy2api-panel](https://github.com/misakano7545/workbuddy2api-panel)，继承自 `linguo2625469/workbuddy2api-panel` 和原始项目 `Sliverkiss/workbuddy2api`。感谢上游作者与贡献者，原作者版权声明保留在 [LICENSE](LICENSE) 中。

本项目采用 MIT 许可，是非官方工具，与腾讯无隶属关系。请仅使用获得授权的账号，并遵守相关服务条款；上游接口变化可能导致功能不可用。

## Star 趋势

[![Star History Chart](https://api.star-history.com/svg?repos=haohaomin/workbuddy2api-panel&type=Date)](https://star-history.com/#haohaomin/workbuddy2api-panel&Date)
