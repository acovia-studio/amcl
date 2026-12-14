# Acovia Minecraft Launcher 项目学习文档

这份文档面向想阅读、修改或继续开发 `amcl` 的人。它不重复 README 的使用说明，而是解释：

- 项目为什么这样分层；
- 一次安装、启动、Mod 下载分别经历了什么；
- 前端页面、弹窗、侧边栏、i18n 和实时日志是怎么组织的；
- 想新增加载器、Mod 源、API 或页面时应该改哪里；
- 哪些地方容易出问题。

项目路径：`/home/fovlin/Projects/amcl`

---

## 1. 项目定位

`amcl` 是一个 Go 编写的 Minecraft Java 版启动器核心，同一套核心提供两个入口：

```text
amcl              ->  默认启动本地 Web 控制台
amcl web          ->  显式启动 Web 控制台
amcl cli          ->  交互式命令行；CLI 命令写作 amcl cli <command>
```

它负责：

1. 读取 Mojang 版本清单；
2. 安装原版客户端、库、资源、natives、日志配置；
3. 安装 Fabric / Quilt / Forge / NeoForge；
4. 管理独立实例（游戏目录、内存、Java、账户、窗口、服务器）；
5. 离线账户和 Microsoft 设备码登录；
6. 搜索并安装 Modrinth / CurseForge Mod；
7. 组装 classpath、JVM 参数和游戏参数并启动 Java；
8. 实时输出游戏日志，支持停止进程。

Web 前端不依赖 Node 构建步骤，所有 HTML/CSS/JS 都嵌进 Go 二进制。

---

## 2. 快速建立心智模型

```text
main.go
  │
  ├─ core.OpenStore(dataDir)
  │     ├─ config.json       设置
  │     ├─ instances.json    实例列表
  │     └─ accounts.json     账户与令牌
  │
  ├─ app.New(store)
  │     ├─ core.Client       所有下载、安装、认证、启动、Mod 操作
  │     ├─ Jobs + Hub       异步任务、进度、SSE 广播
  │     └─ procs            正在运行的游戏进程
  │
  ├─ cli.New(app)            REPL / 一次性命令
  └─ web.New(app)            API + 内嵌前端
```

可以把它理解成：

- `core`：**能力层**。给一个实例，就能安装或启动它。
- `app`：**服务编排层**。给 Web/CLI 提供实例视图、任务、事件、进程状态。
- `cli` / `web`：**入口层**。只负责交互，不重复实现启动器逻辑；
- `modes`：**模式注册层**。集中列出可用入口，新增/删除模式只改这里。

新增模式：

1. 新建 `internal/<name>`，实现 `Run(ctx, *app.App, []string) error`；
2. 在 `internal/modes/modes.go` 的 `All()` 中注册；
3. 需要默认启动时设置 `Default: true`；
4. `main.go` 不需要改。

删除模式时反向操作即可，未注册的模式不会进入二进制入口。

---

## 3. 目录与代码地图

```text
main.go                         全局参数、数据根与模式分发
internal/
  modes/                        入口注册（web、cli）
  core/                         启动器核心
    data.go                     所有远程 URL、镜像映射
    config.go                   Config、默认值、数据目录
    store.go                    JSON 持久化、实例/账户 CRUD
    instance.go                 Instance 数据模型与版本 ID
    account.go                  离线 UUID、账户模型
    client.go                   HTTP 客户端、下载、SHA1、重试、进度
    manifest.go                 Mojang 版本清单、VersionJSON、Argument
    version.go                  inheritsFrom 合并、库去重
    rules.go                    OS/feature 规则判断
    library.go                  Maven 坐标、库下载、natives 解压
    assets.go                   资源索引与对象下载
    install.go                  安装/校验流水线
    loader.go                   Fabric/Quilt/Forge/NeoForge
    java.go                     Java 探测与选择
    auth.go                     Microsoft 设备码、Xbox、Minecraft
    launch.go                   启动参数、classpath、进程
    mod.go                      Modrinth / CurseForge
  app/
    app.go                      服务层、视图、Java 缓存
    instances.go                实例、安装、启动、进程
    accounts.go                 账户与 Microsoft 登录
    mods.go                     Mod 搜索、安装、更新
    modpacks.go                 整合包导入
    versions.go                 版本与加载器查询
    settings.go                 数据目录与配置
    jobs.go                     任务、日志、SSE Hub
  cli/
    cli.go                      REPL、补全、命令分发
    instance.go                 实例命令
    account.go                  账户命令
    config.go                   配置命令
    version.go                  版本/加载器命令
    mod.go                      Mod 命令
    modpack.go                  整合包命令
    java.go                     Java 命令
    helpers.go                  通用命令辅助函数
    render.go                   进度条、字节格式化
    help.go                     帮助文本
  web/
    server.go                   路由、静态资源、服务启动
    handlers_instances.go       实例 API
    handlers_mods.go            Mod API
    handlers_modpacks.go        整合包 API
    handlers_accounts.go        账户 API
    handlers_jobs.go            任务 API / SSE
    handlers_versions.go        版本 API
    handlers_settings.go        设置、Java、状态 API
    mode.go                     web 模式入口与参数
    assets/
      index.html                页面骨架
      style.css                 docs-go 风格主题
      init.js                   主题初始化 + View Transition
      i18n.js                   中英文翻译、DOM 翻译层
      js/
        core.js                 状态、API、格式化、通用 UI
        views.js                页面视图、路由、侧栏
        mods.js                 Mod 页面与更新
        actions.js              表单、任务、事件绑定、启动流程
        main.js                 启动入口
      acovia-hexagon.svg        Logo
  record/
    record.go                   终端日志格式
```

---

## 4. 数据目录

默认数据目录：

| 系统 | 路径 |
| --- | --- |
| Linux | `~/.local/share/amcl` |
| macOS | `~/Library/Application Support/amcl` |
| Windows | `%APPDATA%\amcl` |

可用 `--data-dir` 或 `AMCL_DATA_DIR` 覆盖。

```text
<data>/
  config.json         启动器设置
  instances.json      实例列表
  accounts.json       账户（0600）
  instances/
    <name>/minecraft/ 该实例的游戏目录
      mods/           Mod jar
      saves/          存档
  meta/               版本清单缓存
  versions/           版本 JSON、客户端 jar、natives
  libraries/          Maven 风格库目录
  assets/
    indexes/          资源索引与 .done 标记
    objects/          按 hash 分片的资源
    log_configs/      log4j 配置
  logs/
```

关键点：

- `versions/<id>/<id>.json` 是解析版本链的本地事实来源。
- 加载器配置也写入 `versions/`，例如 `fabric-loader-0.20.1-1.21.4`。
- 资源 `.done` 标记表示完整安装过；启动校验会绕过标记，重新按大小检查缺失文件。

### config.json 示例

```json
{
  "java_path": "",
  "download": {
    "concurrency": 16,
    "retries": 3,
    "mirror": "mojang"
  },
  "web": {
    "address": "127.0.0.1",
    "port": 3280,
    "open": false
  },
  "auth": {
    "microsoft_client_id": ""
  },
  "mods": {
    "curseforge_api_key": ""
  }
}
```

### instances.json 示例

```json
{
  "version": 2,
  "instances": [
    {
      "name": "Survival",
      "version": "1.21.4",
      "loader": "fabric",
      "loader_version": "0.20.1",
      "version_id": "fabric-loader-0.20.1-1.21.4",
      "game_dir": "/home/user/.local/share/amcl/instances/Survival/minecraft",
      "memory_mb": 4096,
      "min_memory_mb": 512,
      "width": 960,
      "height": 540,
      "fullscreen": true,
      "server": "",
      "account_id": "",
      "java_path": "",
      "installed": true
    }
  ]
}
```

---

## 5. 核心数据模型

实例目录直接使用实例名，例如 `instances/Survival/minecraft`。重命名实例会同步重命名目录并更新 `game_dir`；实例运行中或存在进行中的任务时不允许重命名。旧版本生成的 `instances/inst_<hex>/` 会在打开数据目录时自动迁移到实例名目录。

### Instance

`internal/core/instance.go`

```go
type Instance struct {
    Name          string
    Version       string   // Minecraft 版本，例如 1.21.4
    Loader        string   // vanilla/fabric/quilt/forge/neoforge
    LoaderVersion string
    VersionID     string   // versions/ 下的实际目录名
    AccountID     string
    GameDir       string
    JavaPath      string
    MemoryMB      int        // 0 = 自动，不传 -Xmx
    MinMemoryMB   int        // 0 = 自动，不传 -Xms
    Width         int        // 默认 960，只在编辑页修改
    Height        int        // 默认 540，只在编辑页修改
    Fullscreen    bool
    Server        string
    JVMArgs       []string
    GameArgs      []string
    Installed     bool
    InstalledAt   *time.Time
}
```

`ResolvedVersionID()` 负责把“Minecraft 版本 + 加载器 + 加载器版本”变成版本目录名：

```text
1.21.4
fabric-loader-0.20.1-1.21.4
quilt-loader-0.30.2-1.21.4
1.21.4-forge-61.0.1
1.21.4-neoforge-21.4.1
```

Forge/NeoForge 安装器可能生成不同的目录名，因此 `VersionID` 允许覆盖推导结果。

### ResolvedVersion

`internal/core/version.go`

版本 JSON 支持 `inheritsFrom`。Fabric/Quilt 的 profile 只包含增量信息，所以需要把父版本和子版本合并：

- `mainClass` 子版本覆盖父版本；
- `libraries` 父在前、子在后；
- 同一个 `group:artifact[:classifier]` 只保留最后一个版本；
- JVM/game 参数追加；
- assetIndex、JavaVersion、Logging 子版本覆盖。

库去重非常重要：原版和 Fabric 可能分别带 ASM 9.6 和 9.10.1，两者同时进 classpath 会直接崩溃。

### VersionJSON / Argument

Mojang 的参数既可能是字符串，也可能是带 `rules` 的对象：

```json
"--username"
```

```json
{
  "value": ["--width", "${resolution_width}"],
  "rules": [{"action": "allow", "features": {"has_custom_resolution": true}}]
}
```

`Argument` 实现了 `UnmarshalJSON` / `MarshalJSON`，保证重新写入加载器 profile 时不会把参数结构写坏。

---

## 6. 安装流水线

入口：

```go
core.Client.Install(ctx, instance, reporter)
```

完整安装会校验 SHA1；启动前使用：

```go
core.Client.Verify(ctx, instance, reporter)
```

`Verify` 只按大小快速检查已有文件，缺失再下载；不会重新哈希整个资源目录。

### 6.1 原版基础版本

1. 读取 `versions/<id>/<id>.json`；
2. 不存在则从 Mojang manifest 下载 JSON；
3. 解析版本链后统一检查客户端 jar；
4. 下载失败会带重试。

### 6.2 加载器

`internal/core/loader.go`

| 加载器 | 安装方式 |
| --- | --- |
| Fabric | `meta.fabricmc.net` profile JSON |
| Quilt | `meta.quiltmc.org` profile JSON |
| Forge | 下载官方 installer，执行 `--installClient` |
| NeoForge | 下载官方 installer，执行 `--installClient` |

Forge/NeoForge 依赖 Java，因此会先选择兼容 Java 再运行 installer。

### 6.3 解析版本链

`ResolveVersion` 递归读取 `inheritsFrom`，按父 → 子合并。结果包含：

- 最终 mainClass；
- 合并后的 libraries；
- JVM/game 参数；
- assetIndex、logging、client download；
- 实际使用的 base id。

### 6.4 下载客户端与库

- 客户端：`versions/<base>/<base>.jar`
- 库：`libraries/<maven path>`
- 下载先写临时文件，边写边算 SHA1，成功后原子替换。
- `Install` 完整哈希校验；`Verify` 只按大小快速检查。

下载器 `downloadMany` 支持并发、进度、跳过已验证文件。

### 6.5 资源

`EnsureAssets`：

1. 下载资源索引到 `assets/indexes/<id>.json`；
2. 解析 objects；
3. 按 hash 下载到 `assets/objects/xx/<hash>`；
4. 旧版本支持 `virtual` / `map_to_resources`；
5. 写入 `.done` 标记。

### 6.6 natives

旧版本通过 `natives` classifier 下载并解压到：

```text
versions/<version>/natives
```

现代版本把 natives 作为普通 classpath jar，目录仍然创建，但可能为空。

### 6.7 日志配置

下载 `assets/log_configs/...`，启动时替换：

```text
-Dlog4j.configurationFile=${path}
```

---

## 7. 启动流水线

入口：

```go
core.Client.BuildLaunchSpec(ctx, instance, account)
core.StartProcess(ctx, spec, onLine)
```

### 7.1 启动前校验

Web 和 CLI 启动前都会执行 `Verify`：

- 版本 JSON；
- 客户端 jar；
- 库；
- 日志配置；
- 资源；
- natives。

缺什么下载什么。完整安装仍然使用 SHA1。

### 7.2 Java 选择

`SelectJava` 按顺序查找：

1. 实例指定 Java；
2. 全局 Java；
3. `JAVA_HOME`；
4. `PATH`；
5. Linux/macOS/Windows 常见目录；
6. SDKMAN / Gradle JDK。

然后从满足最低 major 的 Java 中选最低版本。EOL 版本（如 16）只要求元数据要求时才使用。

### 7.3 classpath

- 遍历合并后的 libraries；
- 只保留当前 OS/features 允许的库；
- 库路径来自 Maven 坐标；
- 客户端 jar 放最后；
- Windows 用 `;`，其他平台用 `:`。

### 7.4 参数替换

`substitute` 替换所有 `${...}` 占位符，例如：

```text
${auth_player_name}
${auth_uuid}
${auth_access_token}
${version_name}
${game_directory}
${assets_root}
${assets_index_name}
${natives_directory}
${classpath}
${launcher_name}
${resolution_width}
${user_type}
```

未知占位符替换为空字符串。

### 7.5 参数规则

`rules.go` 处理：

- OS 名称；
- 架构；
- features，例如 `has_custom_resolution`、`is_quick_play_multiplayer`。

### 7.6 进程

`StartProcess`：

- `exec.CommandContext` 启动 Java；
- stdout/stderr 重定向到 `<gameDir>/logs/amcl-console.log`，不再依赖启动器的管道；
- 后台 tailer 读取该文件，通过 `onLine` 回调给 CLI 或 Job；
- 游戏使用独立 session（`Setsid`），关闭启动器或终端不会连带关闭 Minecraft；
- `RunningProcess.Stop` 先 `os.Interrupt`，超时再 Kill；
- `Wait()` 可以重复读取最终结果，避免任务卡住；
- 进程表只保存在内存里，启动器重启后不重新接管旧进程；
- 游戏是独立 session，启动器退出后继续在后台运行；
- 进程退出由 `command.Wait()` 监听，`finished` 关闭后 `waitForLaunch` 返回；
- Job 结束通过 SSE 通知前端刷新，不做定时轮询。

---

## 8. 账户与登录

`internal/core/auth.go`

### 离线账户

标准 Java 离线 UUID：

```text
UUID.nameUUIDFromBytes("OfflinePlayer:" + name)
```

Go 中用 MD5 并设置 version 3 / variant 位。

### Microsoft 设备码

流程：

```text
设备码
  -> Microsoft OAuth token
  -> Xbox Live user auth
  -> XSTS
  -> Minecraft services login_with_xbox
  -> Minecraft profile
```

需要 Azure 公共客户端 ID，可配置：

- Web 设置页；
- `config.json` 的 `auth.microsoft_client_id`；
- `AMCL_MICROSOFT_CLIENT_ID`；
- `amcl config set client-id ...`。

令牌保存在 `accounts.json`，文件权限 `0600`。

---

## 9. Mod 下载

`internal/core/mod.go`

支持两个源：

| 源 | 搜索 | 下载 | 说明 |
| --- | --- | --- | --- |
| Modrinth | `/v2/search` | `/v2/project/{id}/version` | 不需要 Key |
| CurseForge | `/v1/mods/search` | `/v1/mods/{id}/files` | 需要 API Key |

### 搜索

使用实例的：

- Minecraft 版本；
- 加载器；
- 查询关键词；
- `offset` / `limit` 分页。

Modrinth 返回 `total_hits`，CurseForge 返回 `pagination.totalCount`；两者统一成 `ModSearchResult`。Mods 页面底部有“上一页 / 下一页”和页码、结果总数。

### 选择文件

- Modrinth：按 loaders + game_versions 过滤，优先 `primary` 文件；
- CurseForge：按 gameVersion + modLoaderType 过滤，优先 Release 类型，否则最新文件。

### 安装

下载到：

```text
<instance>/minecraft/mods/<filename>
```

下载时校验 SHA1（有提供时），文件名经过安全化处理。

### CurseForge Key

申请后填写：

- Web：设置 → CurseForge API Key；
- CLI：`amcl config set curseforge-key <key>`；
- 文件：`config.mods.curseforge_api_key`。

---

## 10. 异步任务与 SSE

`internal/app/jobs.go`

```text
Jobs.Start(kind, target, instanceID, run)
  ├─ 创建 Job
  ├─ 后台 goroutine 执行
  ├─ Job.Report(progress)
  ├─ Job.Log(line)
  └─ Hub.Publish(event)
```

前端通过：

```text
GET /api/events
```

接收：

- `job`：状态、阶段、进度、错误；
- `log`：控制台一行；
- `device_code`：Microsoft 登录设备码。

Job 日志最多保留 2000 行。慢浏览器不会阻塞下载或游戏进程（Hub 使用非阻塞发送）。

进程状态：

```go
App.procs map[instanceID]*RunningProcess
```

用于阻止重复启动、停止游戏、给前端返回 `running`。

---

## 11. Web API

`internal/web/server.go`

| 方法 | 路径 | 作用 |
| --- | --- | --- |
| GET | `/api/state` | 配置、实例、账户、Java、任务 |
| GET | `/api/versions` | Minecraft 版本列表 |
| GET | `/api/loaders/{loader}/{version}` | 加载器版本 |
| GET | `/api/mods/search` | Mod 搜索 |
| GET | `/api/instances/{name}/mods` | 已安装 Mod |
| POST | `/api/instances/{name}/mods` | 安装 Mod |
| GET | `/api/events` | SSE |
| GET | `/api/jobs` / `/api/jobs/{id}` | 任务 |
| POST | `/api/jobs/{id}/cancel` | 取消任务 |
| POST | `/api/instances` | 创建实例 |
| PUT | `/api/instances/{name}` | 修改实例 |
| DELETE | `/api/instances/{name}` | 删除实例 |
| POST | `/api/instances/{name}/install` | 完整安装 |
| POST | `/api/instances/{name}/launch` | 启动 |
| POST | `/api/instances/{name}/stop` | 停止 |
| POST | `/api/accounts/offline` | 离线账户 |
| POST | `/api/accounts/microsoft` | Microsoft 登录 |
| DELETE | `/api/accounts/{id}` | 删除账户 |
| POST | `/api/accounts/{id}/default` | 默认账户 |
| GET/PUT | `/api/settings` | 设置 |

安全：

- 默认只监听 `127.0.0.1`；
- 绑定非 loopback 会警告；
- CSP、`X-Frame-Options`、`nosniff`；
- 没有远程鉴权，不要直接暴露公网。

---

## 12. 前端结构

前端是 `internal/web/assets/js/` 下的原生 ES Module SPA，没有构建步骤。

### 12.1 路由

基于 `location.hash`：

```text
#/                      概览
#/instances             实例列表
#/instances/<name>        实例详情
#/instances/<name>/edit   General 设置页
#/instances/<name>/mods   Mods 管理页
#/versions              版本列表
#/accounts              账户
#/settings              设置
#/jobs/<id>             任务详情
```

`parseRoute()` 解析，`route()` 更新导航和页面标题，`render()` 选择视图。

### 12.2 状态

`state` 保存：

- `data`：`/api/state` 快照；
- `versions`：版本清单；
- `jobs` / `logs`：任务与控制台；
- `picker`：当前选择弹窗；
- `mod*`：Mods 页面状态；
- `consoleQuery`：控制台搜索；
- `installedMods`：已安装 Mod 缓存；
- `loginJob`：Microsoft 登录任务。

原则：**能从 API 或现有数据推导的，不重复持久化**。

### 12.3 搜索

统一逻辑：

```js
matchesSearch(value, query)
filterItems(items, query, fields)
```

用于：

- 版本列表；
- picker 选项；
- 控制台高亮/匹配计数。

Mod 搜索是服务端搜索，因为数据在 Modrinth/CurseForge。

### 12.4 Picker

`pickerField` 生成：

```html
<input type="hidden">
<button class="picker-field">...</button>
```

点击按钮打开统一弹窗：

- 选项少时不显示搜索；
- 长列表（版本、加载器版本）可搜索；
- Java 支持底部自定义路径；
- 所有 picker 使用相同圆角和箭头。

### 12.5 General 设置页

`#/instances/<name>/edit`

编辑侧栏只有两个页面：

- General
- Mods

General 页面把通用、运行时、窗口、服务器、账户设置放在同一页，
不再拆成多个侧栏锚点。保存后回到实例详情。

返回实例链接在侧栏顶部。

### 12.6 Mods 管理页

`#/instances/<name>/mods`

- 已安装 Mod 列表直接展开显示，不再藏在折叠区；
- 显示文件名和大小，并显示已安装数量；
- 右侧“添加模组”打开浏览弹窗；
- 弹窗首次打开自动拉取热门 Mod；
- Modrinth / CurseForge 分段切换后自动重新拉取；
- 搜索结果支持上一页/下一页、页码和总数；
- 每行右侧三点菜单可单独检查更新，工具栏右侧可检查全部 Mod；
- 检查到更新后弹出确认列表，默认勾选“同时更新必需依赖”；
- 安装和更新记录写入实例根目录的 `mods.json`，用于后续比较版本；
- 旧 Mod 可用 Modrinth 文件 SHA1 反查项目；
- 安装或更新后自动刷新页面上的已安装列表。

整合包导入：

- 支持 Modrinth `.mrpack` 和 CurseForge zip；
- 支持本地文件或直接 URL；
- 自动读取 Minecraft 版本与加载器，创建新实例；
- 下载 pack 文件、解压 overrides，CurseForge 文件通过 API 解析；
- 导入作为任务运行，失败会清理未完成的实例。

### 12.7 控制台

- 日志按行渲染，支持 `<mark>` 高亮；
- 搜索框在控制台底部；
- 顶部有“首行 / 尾行 / 清空”；
- 搜索时非匹配行变淡，显示匹配数；
- Enter 跳到下一个匹配。

### 12.8 i18n

`i18n.js` 使用点分 key 的 `i18List`，**不在词典里放占位符**：

```js
var i18List = {
  "ui.version": { en: "Version", "zh-CN": "版本", "zh-TW": "版本" },
  "ui.page_prefix": { en: "Page", "zh-CN": "第", "zh-TW": "第" },
  "ui.page_suffix": { en: "", "zh-CN": "页", "zh-TW": "頁" }
};
```

统一入口：

```js
i18conv("ui.version")
// 版本
```

动态值由渲染函数自己拼接：

```js
function pageLabel(page, pages) {
  return (
    i18conv("ui.page_prefix") + " " + page + " / " + pages + " " +
    i18conv("ui.page_suffix")
  ).trim();
}
```

规则：

- key 一律是 `foo.exp` 形式；
- 词典里没有 `{var}` 占位符；
- 优先当前语言；
- 缺失回退 `en`；
- 再缺失返回 key 本身；
- 数字、文件名、错误信息由渲染层拼接，不进入词典；
- 返回纯字符串，HTML 转义由渲染层负责。

支持语言：

```text
en        English
zh-CN     简体中文
zh-TW     繁體中文
```

所有界面文案都直接调用 `i18conv("ui.foo")`。

- 静态 HTML 用 `data-i18n` / `data-i18n-placeholder` / `data-i18n-title` / `data-i18n-aria-label` 声明 key；
- 动态模板在拼接字符串时调用 `i18conv`；
- 没有英文原文反查表，没有 DOM 全量扫描，也没有 `tHTML`；
- 切换语言时 `setLang` 重新应用静态 key，并派发 `amcl:lang` 让当前页面重绘。

### 12.9 主题

- `init.js` 读取 `localStorage["amcl-theme"]`；
- 支持跟随系统；
- 切换时使用 View Transition 做 0.2s 交叉淡入；
- 不支持 View Transition 的浏览器回退到普通 CSS 过渡。

---

## 13. CLI

`amcl cli` 进入 REPL：

```text
amcl > new "Survival" --version 1.21.4 --loader fabric
amcl > launch "Survival"
```

实现：

- `modes` 注册 `web` / `cli` 入口，默认 `web`；
- `cli.Run` 是无子命令时的模式入口，进入 REPL；
- `CLI.Run` 负责终端、补全、历史；
- `CLI.Execute` 按命令分发到 `instance.go`、`account.go`、`mod.go` 等文件；
- `render.go` 负责安装进度。

一次性命令必须显式指定 CLI 模式：

```bash
amcl cli list
amcl cli mods install "Survival" AANobbMI
amcl cli launch "Survival"
amcl cli pack install /path/to/pack.mrpack
```

---

## 14. 想扩展时改哪里

### 新增加载器

1. `instance.go` 增加常量；
2. `loader.go` 增加版本列表和 profile/installer 安装；
3. `install.go` 的 switch 增加分支；
4. `mod.go` 的 loader 映射（如果该加载器支持 Mod）；
5. 前端 `loaderTypeLabel` / loader picker 选项；
6. 文档与测试。

### 新增 Mod 源

1. `data.go` 加 API base；
2. `mod.go` 定义 search/file 函数；
3. `SearchMods` / `modFile` / `InstallMod` 的 switch 增加 provider；
4. 前端 provider 按钮和翻译；
5. CurseForge 这类需要 Key 的源，在 Config/设置页增加字段。

### 新增 Web 页面

1. `parseRoute` 增加路由；
2. `pageTitle`、`render` 增加分支；
3. 写 `viewXxx()`；
4. 需要侧栏时更新 `renderSidebar` / `applySidebarMode`；
5. 加翻译。

### 新增 API

1. `web/server.go` 注册路由；
2. handler 解码、调用 `app`；
3. `writeJSON` / `writeError`；
4. 前端 `api()` 调用。

---

## 15. 调试与排错

### 看数据目录

```bash
amcl where
amcl where "Survival"
```

### 安装失败

重点检查：

```text
<data>/versions/<version>/<version>.json
<data>/libraries/
<data>/assets/indexes/
<data>/assets/objects/
<data>/versions/<version>/natives/
```

### 启动失败

- `amcl java` 看 Java；
- 查看控制台日志；
- 检查实例的 Java、内存、加载器版本；
- 检查 Mod 是否与版本/加载器匹配；
- Fabric 重复 ASM 类冲突通常意味着库去重失效。

### Web 打不开

- 默认 `http://127.0.0.1:3280/`；
- `amcl web --port ...`；
- 检查端口占用；
- 非 loopback 绑定会打印警告。

### CurseForge 搜索报 Key 未配置

在设置页填写，或：

```bash
amcl config set curseforge-key <key>
```

### 主题/导航闪烁

- 主题：View Transition + `.theme-instant`；
- 内容：模板直接使用 `i18conv` 输出目标语言，再写入 DOM；
- 侧栏：导航时只更新 active，不重建实例列表。

---

## 16. 测试与检查

```bash
gofmt -w .
go test -count=1 ./...
go vet ./...
for f in internal/web/assets/js/*.js; do node --check "$f"; done
node --check internal/web/assets/i18n.js
./build.sh
```

现有测试覆盖：

- 配置默认值；
- 离线 UUID；
- 版本继承与库去重；
- 规则判断；
- 参数序列化；
- 存储与账户；
- Python/Java 版本解析；
- Mod loader 映射；
- 数据 URL；
- CLI 参数解析。

---

## 17. 设计取舍与限制

- **没有使用前端框架**：减少构建步骤，所有资源可直接嵌入二进制；模块按职责拆分，浏览器直接加载。
- **没有使用数据库**：配置/实例/账户用 JSON，易读易迁移；代价是写操作需要整体保存。
- **没有内置 Java**：依赖用户环境或手动指定路径。
- **Forge/NeoForge 依赖官方 installer**：行为与官方一致，但需要 Java，且 installer 输出可能不稳定。
- **Mod 依赖不自动安装**：只安装目标文件；依赖需要用户自行处理。
- **Web 无远程认证**：默认只允许本机访问，不应直接暴露公网。
- **CurseForge 需要 API Key**：没有 Key 时只有 Modrinth 可用。
- **Microsoft 登录需要 Azure Client ID**：项目不内置公共客户端 ID。

---

## 18. 一句话总结

`core` 负责“把 Minecraft 文件准备好并启动 Java”，
`app` 负责“把长任务变成可观察的任务和进程”，
`cli` / `web` 只是两种操作界面；
所有远程地址集中在 `data.go`，所有用户可见文本通过 `i18n.js`。
