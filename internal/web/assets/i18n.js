(function () {
	"use strict";

	var STORAGE_KEY = "amcl-lang";
	var root = document.documentElement;

	var i18List = {
		"ui.skip_to_content": {
			"en": "Skip to content",
			"zh-CN": "跳到主要内容",
			"zh-TW": "跳到主要內容"
		},
		"ui.menu": {
			"en": "Menu",
			"zh-CN": "菜单",
			"zh-TW": "選單"
		},
		"ui.toggle_theme": {
			"en": "Toggle theme",
			"zh-CN": "切换主题",
			"zh-TW": "切換主題"
		},
		"ui.language": {
			"en": "Language",
			"zh-CN": "语言",
			"zh-TW": "語言"
		},
		"ui.overview": {
			"en": "Overview",
			"zh-CN": "概览",
			"zh-TW": "概覽"
		},
		"ui.instances": {
			"en": "Instances",
			"zh-CN": "实例",
			"zh-TW": "實例"
		},
		"ui.versions": {
			"en": "Versions",
			"zh-CN": "版本",
			"zh-TW": "版本"
		},
		"ui.accounts": {
			"en": "Accounts",
			"zh-CN": "账户",
			"zh-TW": "帳戶"
		},
		"ui.settings": {
			"en": "Settings",
			"zh-CN": "设置",
			"zh-TW": "設定"
		},
		"ui.connecting": {
			"en": "Connecting",
			"zh-CN": "连接中",
			"zh-TW": "連線中"
		},
		"ui.live": {
			"en": "Live",
			"zh-CN": "实时",
			"zh-TW": "即時"
		},
		"ui.reconnecting": {
			"en": "Reconnecting",
			"zh-CN": "重连中",
			"zh-TW": "重連中"
		},
		"ui.workspace": {
			"en": "Workspace",
			"zh-CN": "工作区",
			"zh-TW": "工作區"
		},
		"ui.data_directory": {
			"en": "Data directory",
			"zh-CN": "数据目录",
			"zh-TW": "資料目錄"
		},
		"ui.local_only": {
			"en": "local only",
			"zh-CN": "仅本地",
			"zh-TW": "僅本地"
		},
		"ui.loading": {
			"en": "Loading…",
			"zh-CN": "加载中…",
			"zh-TW": "載入中…"
		},
		"ui.no_instances_yet": {
			"en": "No instances yet",
			"zh-CN": "还没有实例",
			"zh-TW": "還沒有實例"
		},
		"ui.dialog": {
			"en": "Dialog",
			"zh-CN": "对话框",
			"zh-TW": "對話方塊"
		},
		"ui.close": {
			"en": "Close",
			"zh-CN": "关闭",
			"zh-TW": "關閉"
		},
		"ui.acovia_mc_launcher": {
			"en": "Acovia MC Launcher",
			"zh-CN": "Acovia MC 启动器",
			"zh-TW": "Acovia MC 啟動器"
		},
		"ui.launcher": {
			"en": "Launcher",
			"zh-CN": "启动器",
			"zh-TW": "啟動器"
		},
		"ui.event_stream": {
			"en": "Event stream",
			"zh-CN": "事件流",
			"zh-TW": "事件流"
		},
		"ui.loading_2": {
			"en": "Loading",
			"zh-CN": "加载中",
			"zh-TW": "載入中"
		},
		"ui.reading_the_local_launcher_state": {
			"en": "Reading the local launcher state…",
			"zh-CN": "正在读取本地启动器状态…",
			"zh-TW": "正在讀取本地啟動器狀態…"
		},
		"ui.the_acovia_mc_launcher_web_console_needs_javascript": {
			"en": "The Acovia MC Launcher web console needs JavaScript.",
			"zh-CN": "Acovia MC 启动器 Web 控制台需要 JavaScript。",
			"zh-TW": "Acovia MC 啟動器 Web 控制台需要 JavaScript。"
		},
		"ui.keep_instances_ready_install_versions_and_launch_minecraft_java_edition_from_one_local_console": {
			"en": "Keep instances ready, install versions and launch Minecraft Java Edition from one local console.",
			"zh-CN": "管理实例、安装版本，并在一个本地控制台里启动 Minecraft Java 版。",
			"zh-TW": "管理實例、安裝版本，並在一個本地控制台裡啟動 Minecraft Java 版。"
		},
		"ui.new_instance": {
			"en": "New instance",
			"zh-CN": "新建实例",
			"zh-TW": "新建實例"
		},
		"ui.running": {
			"en": "Running",
			"zh-CN": "运行中",
			"zh-TW": "執行中"
		},
		"ui.java": {
			"en": "Java",
			"zh-CN": "Java",
			"zh-TW": "Java"
		},
		"ui.game_processes": {
			"en": "game processes",
			"zh-CN": "个游戏进程",
			"zh-TW": "個遊戲程序"
		},
		"ui.nothing_running": {
			"en": "nothing running",
			"zh-CN": "当前没有运行中的游戏",
			"zh-TW": "目前沒有執行中的遊戲"
		},
		"ui.installations_detected": {
			"en": "installations detected",
			"zh-CN": "个已检测安装",
			"zh-TW": "個已檢測安裝"
		},
		"ui.set_a_java_path": {
			"en": "set a Java path",
			"zh-CN": "请设置 Java 路径",
			"zh-TW": "請設定 Java 路徑"
		},
		"ui.add_an_offline_account": {
			"en": "add an offline account",
			"zh-CN": "添加离线账户",
			"zh-TW": "新增離線帳戶"
		},
		"ui.no_default_account": {
			"en": "no default account",
			"zh-CN": "没有默认账户",
			"zh-TW": "沒有預設帳戶"
		},
		"ui.quick_launch": {
			"en": "Quick launch",
			"zh-CN": "快速启动",
			"zh-TW": "快速啟動"
		},
		"ui.all_instances": {
			"en": "All instances →",
			"zh-CN": "全部实例 →",
			"zh-TW": "全部實例 →"
		},
		"ui.recent_activity": {
			"en": "Recent activity",
			"zh-CN": "最近活动",
			"zh-TW": "最近活動"
		},
		"ui.latest_job": {
			"en": "Latest job →",
			"zh-CN": "最新任务 →",
			"zh-TW": "最新任務 →"
		},
		"ui.no_activity_yet": {
			"en": "No activity yet",
			"zh-CN": "还没有活动",
			"zh-TW": "還沒有活動"
		},
		"ui.installs_launches_and_sign_ins_will_appear_here": {
			"en": "Installs, launches and sign-ins will appear here.",
			"zh-CN": "安装、启动和登录记录会显示在这里。",
			"zh-TW": "安裝、啟動和登入記錄會顯示在這裡。"
		},
		"ui.create_an_instance_pick_a_minecraft_version_and_install_it_the_launcher_downloads_the_client_libraries_and_assets_for_you": {
			"en": "Create an instance, pick a Minecraft version and install it. The launcher downloads the client, libraries and assets for you.",
			"zh-CN": "创建一个实例，选择 Minecraft 版本并安装。启动器会自动下载客户端、库和资源文件。",
			"zh-TW": "建立一個實例，選擇 Minecraft 版本並安裝。啟動器會自動下載客戶端、庫和資原始檔。"
		},
		"ui.create_instance": {
			"en": "Create instance",
			"zh-CN": "创建实例",
			"zh-TW": "建立實例"
		},
		"ui.library": {
			"en": "Library",
			"zh-CN": "实例库",
			"zh-TW": "實例庫"
		},
		"ui.each_instance_has_its_own_game_directory_account_java_runtime_and_memory_settings": {
			"en": "Each instance has its own game directory, account, Java runtime and memory settings.",
			"zh-CN": "每个实例都有自己的游戏目录、账户、Java 运行时和内存设置。",
			"zh-TW": "每個實例都有自己的遊戲目錄、帳戶、Java 執行時和記憶體設定。"
		},
		"ui.running_2": {
			"en": "running",
			"zh-CN": "运行中",
			"zh-TW": "執行中"
		},
		"ui.installed": {
			"en": "installed",
			"zh-CN": "已安装",
			"zh-TW": "已安裝"
		},
		"ui.done": {
			"en": "done",
			"zh-CN": "完成",
			"zh-TW": "完成"
		},
		"ui.failed": {
			"en": "failed",
			"zh-CN": "失败",
			"zh-TW": "失敗"
		},
		"ui.cancelled": {
			"en": "cancelled",
			"zh-CN": "已取消",
			"zh-TW": "已取消"
		},
		"ui.stopped": {
			"en": "stopped",
			"zh-CN": "已停止",
			"zh-TW": "已停止"
		},
		"ui.queued": {
			"en": "queued",
			"zh-CN": "排队中",
			"zh-TW": "排隊中"
		},
		"ui.succeeded": {
			"en": "succeeded",
			"zh-CN": "成功",
			"zh-TW": "成功"
		},
		"ui.unknown": {
			"en": "unknown",
			"zh-CN": "未知",
			"zh-TW": "未知"
		},
		"ui.install": {
			"en": "Install",
			"zh-CN": "安装",
			"zh-TW": "安裝"
		},
		"ui.launch": {
			"en": "Launch",
			"zh-CN": "启动",
			"zh-TW": "啟動"
		},
		"ui.sign_in": {
			"en": "Sign in",
			"zh-CN": "登录",
			"zh-TW": "登入"
		},
		"ui.task": {
			"en": "Task",
			"zh-CN": "任务",
			"zh-TW": "任務"
		},
		"ui.tasks": {
			"en": "Tasks",
			"zh-CN": "任务",
			"zh-TW": "任務"
		},
		"ui.ongoing": {
			"en": "Ongoing",
			"zh-CN": "进行中",
			"zh-TW": "進行中"
		},
		"ui.recent": {
			"en": "Recent",
			"zh-CN": "最近",
			"zh-TW": "最近"
		},
		"ui.no_tasks_are_running": {
			"en": "No tasks are running.",
			"zh-CN": "当前没有进行中的任务。",
			"zh-TW": "目前沒有進行中的任務。"
		},
		"ui.installs_downloads_and_sign_ins_appear_here_while_they_are_running": {
			"en": "Installs, downloads and sign-ins appear here while they are running.",
			"zh-CN": "安装、下载和登录任务会在进行时显示在这里。",
			"zh-TW": "安裝、下載和登入任務會在進行時顯示在這裡。"
		},
		"ui.running_and_recent_installs_downloads_and_sign_ins": {
			"en": "Running and recent installs, downloads and sign-ins.",
			"zh-CN": "正在运行和最近的安装、下载与登录任务。",
			"zh-TW": "正在執行和最近的安裝、下載與登入任務。"
		},
		"ui.target": {
			"en": "Target",
			"zh-CN": "目标",
			"zh-TW": "目標"
		},
		"ui.started": {
			"en": "Started",
			"zh-CN": "开始时间",
			"zh-TW": "開始時間"
		},
		"ui.progress": {
			"en": "Progress",
			"zh-CN": "进度",
			"zh-TW": "進度"
		},
		"ui.stop": {
			"en": "Stop",
			"zh-CN": "停止",
			"zh-TW": "停止"
		},
		"ui.console": {
			"en": "Console",
			"zh-CN": "控制台",
			"zh-TW": "控制台"
		},
		"ui.edit": {
			"en": "Edit",
			"zh-CN": "编辑",
			"zh-TW": "編輯"
		},
		"ui.delete": {
			"en": "Delete",
			"zh-CN": "删除",
			"zh-TW": "刪除"
		},
		"ui.instance_not_found": {
			"en": "Instance not found",
			"zh-CN": "找不到实例",
			"zh-TW": "找不到實例"
		},
		"ui.instance": {
			"en": "Instance",
			"zh-CN": "实例",
			"zh-TW": "實例"
		},
		"ui.this_instance_does_not_exist_or_has_been_deleted": {
			"en": "This instance does not exist or has been deleted.",
			"zh-CN": "该实例不存在或已被删除。",
			"zh-TW": "該實例不存在或已被刪除。"
		},
		"ui.back_to_instances": {
			"en": "Back to instances",
			"zh-CN": "返回实例列表",
			"zh-TW": "返回實例列表"
		},
		"ui.back_to_overview": {
			"en": "Back to overview",
			"zh-CN": "返回概览",
			"zh-TW": "返回概覽"
		},
		"ui.status": {
			"en": "Status",
			"zh-CN": "状态",
			"zh-TW": "狀態"
		},
		"ui.minecraft": {
			"en": "Minecraft",
			"zh-CN": "Minecraft",
			"zh-TW": "Minecraft"
		},
		"ui.loader": {
			"en": "Loader",
			"zh-CN": "加载器",
			"zh-TW": "載入器"
		},
		"ui.account": {
			"en": "Account",
			"zh-CN": "账户",
			"zh-TW": "帳戶"
		},
		"ui.memory": {
			"en": "Memory",
			"zh-CN": "内存",
			"zh-TW": "記憶體"
		},
		"ui.automatic": {
			"en": "Automatic",
			"zh-CN": "自动",
			"zh-TW": "自動"
		},
		"ui.auto": {
			"en": "Auto",
			"zh-CN": "自动",
			"zh-TW": "自動"
		},
		"ui.window": {
			"en": "Window",
			"zh-CN": "窗口",
			"zh-TW": "視窗"
		},
		"ui.server": {
			"en": "Server",
			"zh-CN": "服务器",
			"zh-TW": "伺服器"
		},
		"ui.game_directory": {
			"en": "Game directory",
			"zh-CN": "游戏目录",
			"zh-TW": "遊戲目錄"
		},
		"ui.none": {
			"en": "none",
			"zh-CN": "无",
			"zh-TW": "無"
		},
		"ui.not_set": {
			"en": "not set",
			"zh-CN": "未设置",
			"zh-TW": "未設定"
		},
		"ui.auto_detect": {
			"en": "auto-detect",
			"zh-CN": "自动检测",
			"zh-TW": "自動檢測"
		},
		"ui.default_account": {
			"en": "default account",
			"zh-CN": "默认账户",
			"zh-TW": "預設帳戶"
		},
		"ui.min": {
			"en": "min",
			"zh-CN": "最小",
			"zh-TW": "最小"
		},
		"ui.never": {
			"en": "never",
			"zh-CN": "从未",
			"zh-TW": "從未"
		},
		"ui.clear": {
			"en": "Clear",
			"zh-CN": "清空",
			"zh-TW": "清空"
		},
		"ui.top": {
			"en": "Top",
			"zh-CN": "首行",
			"zh-TW": "首行"
		},
		"ui.bottom": {
			"en": "Bottom",
			"zh-CN": "尾行",
			"zh-TW": "尾行"
		},
		"ui.search_output": {
			"en": "Search output",
			"zh-CN": "搜索输出",
			"zh-TW": "搜尋輸出"
		},
		"ui.cancel": {
			"en": "Cancel",
			"zh-CN": "取消",
			"zh-TW": "取消"
		},
		"ui.loading_output": {
			"en": "Loading output…",
			"zh-CN": "正在加载输出…",
			"zh-TW": "正在載入輸出…"
		},
		"ui.no_console_output_yet_install_or_launch_the_instance_to_see_logs": {
			"en": "No console output yet. Install or launch the instance to see logs.",
			"zh-CN": "还没有控制台输出。安装或启动实例后可查看日志。",
			"zh-TW": "還沒有控制台輸出。安裝或啟動實例後可檢視日誌。"
		},
		"ui.no_console_output_was_recorded": {
			"en": "No console output was recorded.",
			"zh-CN": "没有记录到控制台输出。",
			"zh-TW": "沒有記錄到控制台輸出。"
		},
		"ui.mojang_manifest": {
			"en": "Mojang manifest",
			"zh-CN": "Mojang 版本清单",
			"zh-TW": "Mojang 版本清單"
		},
		"ui.version": {
			"en": "Version",
			"zh-CN": "版本",
			"zh-TW": "版本"
		},
		"ui.type": {
			"en": "Type",
			"zh-CN": "类型",
			"zh-TW": "型別"
		},
		"ui.released": {
			"en": "Released",
			"zh-CN": "发布时间",
			"zh-TW": "釋出時間"
		},
		"ui.refresh": {
			"en": "Refresh",
			"zh-CN": "刷新",
			"zh-TW": "重新整理"
		},
		"ui.search_versions": {
			"en": "Search versions",
			"zh-CN": "搜索版本",
			"zh-TW": "搜尋版本"
		},
		"ui.show_snapshots_and_old_versions": {
			"en": "Show snapshots and old versions",
			"zh-CN": "显示快照和旧版本",
			"zh-TW": "顯示快照和舊版本"
		},
		"ui.could_not_load_versions": {
			"en": "Could not load versions",
			"zh-CN": "无法加载版本列表",
			"zh-TW": "無法載入版本列表"
		},
		"ui.try_again": {
			"en": "Try again",
			"zh-CN": "重试",
			"zh-TW": "重試"
		},
		"ui.loading_the_version_manifest": {
			"en": "Loading the version manifest…",
			"zh-CN": "正在加载版本清单…",
			"zh-TW": "正在載入版本清單…"
		},
		"ui.choose_a_release_or_snapshot_and_turn_it_into_an_instance_with_the_loader_of_your_choice": {
			"en": "Choose a release or snapshot and turn it into an instance with the loader of your choice.",
			"zh-CN": "选择一个正式版或快照，并用你需要的加载器创建实例。",
			"zh-TW": "選擇一個正式版或快照，並用你需要的載入器建立實例。"
		},
		"ui.release": {
			"en": "release",
			"zh-CN": "正式版",
			"zh-TW": "正式版"
		},
		"ui.snapshot": {
			"en": "snapshot",
			"zh-CN": "快照",
			"zh-TW": "快照"
		},
		"ui.old_beta": {
			"en": "old_beta",
			"zh-CN": "旧 Beta",
			"zh-TW": "舊 Beta"
		},
		"ui.old_alpha": {
			"en": "old_alpha",
			"zh-CN": "旧 Alpha",
			"zh-TW": "舊 Alpha"
		},
		"ui.offline": {
			"en": "offline",
			"zh-CN": "离线",
			"zh-TW": "離線"
		},
		"ui.microsoft": {
			"en": "microsoft",
			"zh-CN": "Microsoft",
			"zh-TW": "Microsoft"
		},
		"ui.identity": {
			"en": "Identity",
			"zh-CN": "身份",
			"zh-TW": "身份"
		},
		"ui.the_selected_account_supplies_the_player_name_uuid_and_access_token_when_the_game_starts": {
			"en": "The selected account supplies the player name, UUID and access token when the game starts.",
			"zh-CN": "启动游戏时会使用所选账户的玩家名、UUID 和访问令牌。",
			"zh-TW": "啟動遊戲時會使用所選帳戶的玩家名、UUID 和訪問令牌。"
		},
		"ui.offline_account": {
			"en": "Offline account",
			"zh-CN": "离线账户",
			"zh-TW": "離線帳戶"
		},
		"ui.microsoft_sign_in": {
			"en": "Microsoft sign-in",
			"zh-CN": "Microsoft 登录",
			"zh-TW": "Microsoft 登入"
		},
		"ui.default": {
			"en": "Default",
			"zh-CN": "默认",
			"zh-TW": "預設"
		},
		"ui.ready": {
			"en": "ready",
			"zh-CN": "就绪",
			"zh-TW": "就緒"
		},
		"ui.token_expired": {
			"en": "token expired",
			"zh-CN": "令牌已过期",
			"zh-TW": "令牌已過期"
		},
		"ui.use_as_default": {
			"en": "Use as default",
			"zh-CN": "设为默认",
			"zh-TW": "設為預設"
		},
		"ui.remove": {
			"en": "Remove",
			"zh-CN": "移除",
			"zh-TW": "移除"
		},
		"ui.no_accounts_yet": {
			"en": "No accounts yet",
			"zh-CN": "还没有账户",
			"zh-TW": "還沒有帳戶"
		},
		"ui.offline_accounts_work_immediately_microsoft_accounts_use_the_device_code_flow_and_can_join_online_mode_servers": {
			"en": "Offline accounts work immediately. Microsoft accounts use the device-code flow and can join online-mode servers.",
			"zh-CN": "离线账户可直接使用。Microsoft 账户通过设备码登录，可加入正版验证服务器。",
			"zh-TW": "離線帳戶可直接使用。Microsoft 帳戶通過裝置碼登入，可加入正版驗證伺服器。"
		},
		"ui.add_offline_account": {
			"en": "Add offline account",
			"zh-CN": "添加离线账户",
			"zh-TW": "新增離線帳戶"
		},
		"ui.sign_in_with_microsoft": {
			"en": "Sign in with Microsoft",
			"zh-CN": "使用 Microsoft 登录",
			"zh-TW": "使用 Microsoft 登入"
		},
		"ui.microsoft_client_id": {
			"en": "Microsoft client id",
			"zh-CN": "Microsoft 客户端 ID",
			"zh-TW": "Microsoft 客戶端 ID"
		},
		"ui.configured_device_code_sign_in_is_ready": {
			"en": "Configured. Device-code sign-in is ready.",
			"zh-CN": "已配置，设备码登录可用。",
			"zh-TW": "已配置，裝置碼登入可用。"
		},
		"ui.not_configured_add_an_azure_public_client_id_in_settings_before_signing_in_with_microsoft": {
			"en": "Not configured. Add an Azure public client id in Settings before signing in with Microsoft.",
			"zh-CN": "尚未配置。请先在设置中填写 Azure 公共客户端 ID，再使用 Microsoft 登录。",
			"zh-TW": "尚未配置。請先在設定中填寫 Azure 公共客戶端 ID，再使用 Microsoft 登入。"
		},
		"ui.download_sources_java_runtime_and_the_microsoft_application_used_for_device_code_sign_in": {
			"en": "Download sources, Java runtime and the Microsoft application used for device-code sign-in.",
			"zh-CN": "下载源、Java 运行时，以及用于设备码登录的 Microsoft 应用。",
			"zh-TW": "下載源、Java 執行時，以及用於裝置碼登入的 Microsoft 應用。"
		},
		"ui.runtime": {
			"en": "Runtime",
			"zh-CN": "运行时",
			"zh-TW": "執行時"
		},
		"ui.saved_in_config_json": {
			"en": "Saved in config.json",
			"zh-CN": "保存在 config.json",
			"zh-TW": "儲存在 config.json"
		},
		"ui.java_executable": {
			"en": "Java executable",
			"zh-CN": "Java 可执行文件",
			"zh-TW": "Java 執行檔"
		},
		"ui.leave_empty_to_select_the_lowest_compatible_java_automatically": {
			"en": "Leave empty to select the lowest compatible Java automatically.",
			"zh-CN": "留空时会自动选择满足要求的最低 Java 版本。",
			"zh-TW": "留空時會自動選擇滿足要求的最低 Java 版本。"
		},
		"ui.download_source": {
			"en": "Download source",
			"zh-CN": "下载源",
			"zh-TW": "下載源"
		},
		"ui.mojang_official": {
			"en": "Mojang (official)",
			"zh-CN": "Mojang（官方）",
			"zh-TW": "Mojang（官方）"
		},
		"ui.bmclapi_china_mirror": {
			"en": "BMCLAPI (China mirror)",
			"zh-CN": "BMCLAPI（中国镜像）",
			"zh-TW": "BMCLAPI（中國映象）"
		},
		"ui.mirror_for_the_version_manifest_libraries_and_assets": {
			"en": "Mirror for the version manifest, libraries and assets.",
			"zh-CN": "用于版本清单、库文件和资源文件的镜像。",
			"zh-TW": "用於版本清單、庫檔案和資原始檔的映象。"
		},
		"ui.download_concurrency": {
			"en": "Download concurrency",
			"zh-CN": "下载并发数",
			"zh-TW": "下載併發數"
		},
		"ui.download_retries": {
			"en": "Download retries",
			"zh-CN": "下载重试次数",
			"zh-TW": "下載重試次數"
		},
		"ui.azure_public_client_id": {
			"en": "Azure public client id",
			"zh-CN": "Azure 公共客户端 ID",
			"zh-TW": "Azure 公共客戶端 ID"
		},
		"ui.required_for_microsoft_device_code_sign_in": {
			"en": "Required for Microsoft device-code sign-in.",
			"zh-CN": "Microsoft 设备码登录需要此项。",
			"zh-TW": "Microsoft 裝置碼登入需要此項。"
		},
		"ui.web_address": {
			"en": "Web address",
			"zh-CN": "Web 地址",
			"zh-TW": "Web 地址"
		},
		"ui.web_port": {
			"en": "Web port",
			"zh-CN": "Web 端口",
			"zh-TW": "Web 埠"
		},
		"ui.restart_amcl_web_to_apply": {
			"en": "Restart amcl web to apply.",
			"zh-CN": "重启 amcl web 后生效。",
			"zh-TW": "重啟 amcl web 後生效。"
		},
		"ui.save_settings": {
			"en": "Save settings",
			"zh-CN": "保存设置",
			"zh-TW": "儲存設定"
		},
		"ui.detected_java": {
			"en": "Detected Java",
			"zh-CN": "已检测的 Java",
			"zh-TW": "已檢測的 Java"
		},
		"ui.vendor": {
			"en": "Vendor",
			"zh-CN": "供应商",
			"zh-TW": "供應商"
		},
		"ui.use": {
			"en": "Use",
			"zh-CN": "使用",
			"zh-TW": "使用"
		},
		"ui.in_use": {
			"en": "In use",
			"zh-CN": "正在使用",
			"zh-TW": "正在使用"
		},
		"ui.no_java_installation_detected_install_java_17_or_newer_or_set_a_path_manually": {
			"en": "No Java installation detected. Install Java 17 or newer, or set a path manually.",
			"zh-CN": "没有检测到 Java。请安装 Java 17 或更高版本，或手动填写路径。",
			"zh-TW": "沒有檢測到 Java。請安裝 Java 17 或更高版本，或手動填寫路徑。"
		},
		"ui.settings_saved": {
			"en": "Settings saved",
			"zh-CN": "设置已保存",
			"zh-TW": "設定已儲存"
		},
		"ui.java_path_selected_save_settings_to_apply": {
			"en": "Java path selected; save settings to apply",
			"zh-CN": "已选择 Java 路径，保存设置后生效。",
			"zh-TW": "已選擇 Java 路徑，儲存設定後生效。"
		},
		"ui.delete_instance": {
			"en": "Delete instance",
			"zh-CN": "删除实例",
			"zh-TW": "刪除實例"
		},
		"ui.also_delete_the_game_directory": {
			"en": "Also delete the game directory",
			"zh-CN": "同时删除游戏目录",
			"zh-TW": "同時刪除遊戲目錄"
		},
		"ui.player_name": {
			"en": "Player name",
			"zh-CN": "玩家名",
			"zh-TW": "玩家名"
		},
		"ui.offline_mode_works_on_servers_that_do_not_verify_accounts": {
			"en": "Offline mode works on servers that do not verify accounts.",
			"zh-CN": "离线模式适用于不验证账户的服务器。",
			"zh-TW": "離線模式適用於不驗證帳戶的伺服器。"
		},
		"ui.add_account": {
			"en": "Add account",
			"zh-CN": "添加账户",
			"zh-TW": "新增帳戶"
		},
		"ui.also_saved_in_settings_for_later_sign_ins": {
			"en": "Also saved in Settings for later sign-ins.",
			"zh-CN": "也会保存到设置中供以后登录使用。",
			"zh-TW": "也會儲存到設定中供以後登入使用。"
		},
		"ui.the_launcher_will_request_a_device_code_open_the_microsoft_page_enter_the_code_and_approve_the_sign_in": {
			"en": "The launcher will request a device code. Open the Microsoft page, enter the code and approve the sign-in.",
			"zh-CN": "启动器会请求设备码。请在 Microsoft 页面输入代码并确认登录。",
			"zh-TW": "啟動器會請求裝置碼。請在 Microsoft 頁面輸入程式碼並確認登入。"
		},
		"ui.start_sign_in": {
			"en": "Start sign-in",
			"zh-CN": "开始登录",
			"zh-TW": "開始登入"
		},
		"ui.open_the_link_below_and_enter_this_code": {
			"en": "Open the link below and enter this code:",
			"zh-CN": "打开下面的链接并输入此代码：",
			"zh-TW": "開啟下面的連結並輸入此程式碼："
		},
		"ui.waiting_for_microsoft": {
			"en": "Waiting for Microsoft…",
			"zh-CN": "正在等待 Microsoft…",
			"zh-TW": "正在等待 Microsoft…"
		},
		"ui.remove_account": {
			"en": "Remove account",
			"zh-CN": "移除账户",
			"zh-TW": "移除帳戶"
		},
		"ui.name": {
			"en": "Name",
			"zh-CN": "名称",
			"zh-TW": "名稱"
		},
		"ui.minecraft_version": {
			"en": "Minecraft version",
			"zh-CN": "Minecraft 版本",
			"zh-TW": "Minecraft 版本"
		},
		"ui.pick_a_release_from_the_version_list": {
			"en": "Pick a release from the version list.",
			"zh-CN": "从版本列表中选择一个正式版。",
			"zh-TW": "從版本列表中選擇一個正式版。"
		},
		"ui.select_version": {
			"en": "Select version",
			"zh-CN": "选择版本",
			"zh-TW": "選擇版本"
		},
		"ui.select_minecraft_version": {
			"en": "Select Minecraft version",
			"zh-CN": "选择 Minecraft 版本",
			"zh-TW": "選擇 Minecraft 版本"
		},
		"ui.select_account": {
			"en": "Select account",
			"zh-CN": "选择账户",
			"zh-TW": "選擇帳戶"
		},
		"ui.select_java": {
			"en": "Select Java",
			"zh-CN": "选择 Java",
			"zh-TW": "選擇 Java"
		},
		"ui.select_download_source": {
			"en": "Select download source",
			"zh-CN": "选择下载源",
			"zh-TW": "選擇下載源"
		},
		"ui.english": {
			"en": "English",
			"zh-CN": "英文",
			"zh-TW": "英文"
		},
		"ui.search_accounts": {
			"en": "Search accounts",
			"zh-CN": "搜索账户",
			"zh-TW": "搜尋帳戶"
		},
		"ui.search_java_installations": {
			"en": "Search Java installations",
			"zh-CN": "搜索 Java 安装",
			"zh-TW": "搜尋 Java 安裝"
		},
		"ui.custom_value": {
			"en": "Custom value",
			"zh-CN": "自定义值",
			"zh-TW": "自定義值"
		},
		"ui.custom_java_path": {
			"en": "Custom Java path",
			"zh-CN": "自定义 Java 路径",
			"zh-TW": "自定義 Java 路徑"
		},
		"ui.auto_detect_2": {
			"en": "Auto-detect",
			"zh-CN": "自动检测",
			"zh-TW": "自動檢測"
		},
		"ui.search": {
			"en": "Search",
			"zh-CN": "搜索",
			"zh-TW": "搜尋"
		},
		"ui.search_builds": {
			"en": "Search builds",
			"zh-CN": "搜索构建",
			"zh-TW": "搜尋構建"
		},
		"ui.stable": {
			"en": "Stable",
			"zh-CN": "稳定",
			"zh-TW": "穩定"
		},
		"ui.unstable": {
			"en": "Unstable",
			"zh-CN": "不稳定",
			"zh-TW": "不穩定"
		},
		"ui.no_results": {
			"en": "No results",
			"zh-CN": "没有匹配结果",
			"zh-TW": "沒有匹配結果"
		},
		"ui.vanilla": {
			"en": "Vanilla",
			"zh-CN": "原版",
			"zh-TW": "原版"
		},
		"ui.loader_version": {
			"en": "Loader version",
			"zh-CN": "加载器版本",
			"zh-TW": "載入器版本"
		},
		"ui.vanilla_needs_no_loader_version": {
			"en": "Vanilla needs no loader version.",
			"zh-CN": "原版不需要加载器版本。",
			"zh-TW": "原版不需要載入器版本。"
		},
		"ui.bundled_with_vanilla": {
			"en": "Bundled with Vanilla",
			"zh-CN": "随原版提供",
			"zh-TW": "隨原版提供"
		},
		"ui.unavailable": {
			"en": "Unavailable",
			"zh-CN": "不可用",
			"zh-TW": "不可用"
		},
		"ui.no_builds_found_for_this_version": {
			"en": "No builds found for this version.",
			"zh-CN": "此版本没有可用构建。",
			"zh-TW": "此版本沒有可用構建。"
		},
		"ui.maximum_memory_mib": {
			"en": "Maximum memory (MiB)",
			"zh-CN": "最大内存（MiB）",
			"zh-TW": "最大記憶體（MiB）"
		},
		"ui.initial_memory_mib": {
			"en": "Initial memory (MiB)",
			"zh-CN": "初始内存（MiB）",
			"zh-TW": "初始記憶體（MiB）"
		},
		"ui.window_width": {
			"en": "Window width",
			"zh-CN": "窗口宽度",
			"zh-TW": "視窗寬度"
		},
		"ui.window_height": {
			"en": "Window height",
			"zh-CN": "窗口高度",
			"zh-TW": "視窗高度"
		},
		"ui.optional_the_client_joins_this_address_after_start": {
			"en": "Optional. The client joins this address after start.",
			"zh-CN": "可选。启动后客户端会加入此地址。",
			"zh-TW": "可選。啟動後客戶端會加入此地址。"
		},
		"ui.use_default_account": {
			"en": "Use default account",
			"zh-CN": "使用默认账户",
			"zh-TW": "使用預設帳戶"
		},
		"ui.start_fullscreen": {
			"en": "Start fullscreen",
			"zh-CN": "启动时全屏",
			"zh-TW": "啟動時全屏"
		},
		"ui.save_changes": {
			"en": "Save changes",
			"zh-CN": "保存更改",
			"zh-TW": "儲存更改"
		},
		"ui.name_and_minecraft_version_are_required": {
			"en": "Name and Minecraft version are required.",
			"zh-CN": "名称和 Minecraft 版本为必填项。",
			"zh-TW": "名稱和 Minecraft 版本為必填項。"
		},
		"ui.choose_a_loader_version_or_switch_to_vanilla": {
			"en": "Choose a loader version or switch to Vanilla.",
			"zh-CN": "请选择加载器版本，或切换到原版。",
			"zh-TW": "請選擇載入器版本，或切換到原版。"
		},
		"ui.install_started": {
			"en": "Install started",
			"zh-CN": "安装已开始",
			"zh-TW": "安裝已開始"
		},
		"ui.launch_started": {
			"en": "Launch started",
			"zh-CN": "启动已开始",
			"zh-TW": "啟動已開始"
		},
		"ui.add_an_account_before_launching": {
			"en": "Add an account before launching",
			"zh-CN": "启动前请先添加账户",
			"zh-TW": "啟動前請先新增帳戶"
		},
		"ui.stop_requested": {
			"en": "Stop requested",
			"zh-CN": "已请求停止",
			"zh-TW": "已請求停止"
		},
		"ui.instance_deleted": {
			"en": "Instance deleted",
			"zh-CN": "实例已删除",
			"zh-TW": "實例已刪除"
		},
		"ui.task_cancelled": {
			"en": "Task cancelled",
			"zh-CN": "任务已取消",
			"zh-TW": "任務已取消"
		},
		"ui.state_refreshed": {
			"en": "State refreshed",
			"zh-CN": "状态已刷新",
			"zh-TW": "狀態已重新整理"
		},
		"ui.default_account_changed": {
			"en": "Default account changed",
			"zh-CN": "默认账户已更改",
			"zh-TW": "預設帳戶已更改"
		},
		"ui.offline_account_added": {
			"en": "Offline account added",
			"zh-CN": "离线账户已添加",
			"zh-TW": "離線帳戶已新增"
		},
		"ui.account_removed": {
			"en": "Account removed",
			"zh-CN": "账户已移除",
			"zh-TW": "帳戶已移除"
		},
		"ui.microsoft_account_added": {
			"en": "Microsoft account added",
			"zh-CN": "Microsoft 账户已添加",
			"zh-TW": "Microsoft 帳戶已新增"
		},
		"ui.instance_updated": {
			"en": "Instance updated",
			"zh-CN": "实例已更新",
			"zh-TW": "實例已更新"
		},
		"ui.instance_created": {
			"en": "Instance created",
			"zh-CN": "实例已创建",
			"zh-TW": "實例已建立"
		},
		"ui.could_not_reach_the_launcher": {
			"en": "Could not reach the launcher",
			"zh-CN": "无法连接启动器",
			"zh-TW": "無法連線啟動器"
		},
		"ui.retry": {
			"en": "Retry",
			"zh-CN": "重试",
			"zh-TW": "重試"
		},
		"ui.job_not_found": {
			"en": "Job not found",
			"zh-CN": "找不到任务",
			"zh-TW": "找不到任務"
		},
		"ui.this_task_is_no_longer_available": {
			"en": "This task is no longer available.",
			"zh-CN": "该任务已不可用。",
			"zh-TW": "該任務已不可用。"
		},
		"ui.activity": {
			"en": "Activity",
			"zh-CN": "活动",
			"zh-TW": "活動"
		},
		"ui.open_instance": {
			"en": "Open instance",
			"zh-CN": "打开实例",
			"zh-TW": "開啟實例"
		},
		"ui.cancel_task": {
			"en": "Cancel task",
			"zh-CN": "取消任务",
			"zh-TW": "取消任務"
		},
		"ui.mods": {
			"en": "Mods",
			"zh-CN": "模组",
			"zh-TW": "模組"
		},
		"ui.modpack": {
			"en": "Modpack",
			"zh-CN": "整合包",
			"zh-TW": "整合包"
		},
		"ui.import_modpack": {
			"en": "Import modpack",
			"zh-CN": "导入整合包",
			"zh-TW": "匯入整合包"
		},
		"ui.modpack_url": {
			"en": "Modpack URL",
			"zh-CN": "整合包 URL",
			"zh-TW": "整合包 URL"
		},
		"ui.or_choose_a_file": {
			"en": "Or choose a file",
			"zh-CN": "或选择文件",
			"zh-TW": "或選擇檔案"
		},
		"ui.direct_mrpack_or_curseforge_zip_url": {
			"en": "Direct .mrpack or CurseForge zip URL.",
			"zh-CN": "直接填写 .mrpack 或 CurseForge zip 链接。",
			"zh-TW": "直接填寫 .mrpack 或 CurseForge zip 連結。"
		},
		"ui.the_file_is_read_by_the_local_launcher": {
			"en": "The file is read by the local launcher.",
			"zh-CN": "文件由本地启动器读取。",
			"zh-TW": "檔案由本地啟動器讀取。"
		},
		"ui.url_or_file_is_required": {
			"en": "URL or file is required.",
			"zh-CN": "请填写 URL 或选择文件。",
			"zh-TW": "請填寫 URL 或選擇檔案。"
		},
		"ui.modpack_import_started": {
			"en": "Modpack import started",
			"zh-CN": "整合包导入已开始",
			"zh-TW": "整合包匯入已開始"
		},
		"ui.modpack_imported": {
			"en": "Modpack imported",
			"zh-CN": "整合包导入完成",
			"zh-TW": "整合包匯入完成"
		},
		"ui.update": {
			"en": "Update",
			"zh-CN": "更新",
			"zh-TW": "更新"
		},
		"ui.check_updates": {
			"en": "Check updates",
			"zh-CN": "检查更新",
			"zh-TW": "檢查更新"
		},
		"ui.check_update": {
			"en": "Check update",
			"zh-CN": "检查更新",
			"zh-TW": "檢查更新"
		},
		"ui.update_mods": {
			"en": "Update mods",
			"zh-CN": "更新模组",
			"zh-TW": "更新模組"
		},
		"ui.update_started": {
			"en": "Update started",
			"zh-CN": "更新已开始",
			"zh-TW": "更新已開始"
		},
		"ui.checking": {
			"en": "Checking…",
			"zh-CN": "检查中…",
			"zh-TW": "檢查中…"
		},
		"ui.all_mods_are_up_to_date": {
			"en": "All mods are up to date.",
			"zh-CN": "所有模组都是最新版本。",
			"zh-TW": "所有模組都是最新版本。"
		},
		"ui.select_the_mods_to_update": {
			"en": "Select the mods to update.",
			"zh-CN": "选择要更新的模组。",
			"zh-TW": "選擇要更新的模組。"
		},
		"ui.also_update_required_dependencies": {
			"en": "Also update required dependencies",
			"zh-CN": "同时更新必需依赖",
			"zh-TW": "同時更新必需依賴"
		},
		"ui.select_at_least_one_mod": {
			"en": "Select at least one mod.",
			"zh-CN": "至少选择一个模组。",
			"zh-TW": "至少選擇一個模組。"
		},
		"ui.mods_updated_restart_the_game_to_load_them": {
			"en": "Mods updated. Restart the game to load them.",
			"zh-CN": "模组已更新，重启游戏后生效。",
			"zh-TW": "模組已更新，重啟遊戲後生效。"
		},
		"ui.installed_mods": {
			"en": "Installed mods",
			"zh-CN": "已安装模组",
			"zh-TW": "已安裝模組"
		},
		"ui.add_mods": {
			"en": "Add mods",
			"zh-CN": "添加模组",
			"zh-TW": "新增模組"
		},
		"ui.mods_disabled": {
			"en": "Mods disabled",
			"zh-CN": "模组已禁用",
			"zh-TW": "模組已停用"
		},
		"ui.back": {
			"en": "Back",
			"zh-CN": "返回",
			"zh-TW": "返回"
		},
		"ui.general": {
			"en": "General",
			"zh-CN": "通用",
			"zh-TW": "通用"
		},
		"ui.instance_settings": {
			"en": "Instance settings",
			"zh-CN": "实例设置",
			"zh-TW": "實例設定"
		},
		"ui.previous": {
			"en": "Previous",
			"zh-CN": "上一页",
			"zh-TW": "上一頁"
		},
		"ui.next": {
			"en": "Next",
			"zh-CN": "下一页",
			"zh-TW": "下一頁"
		},
		"ui.back_to_instance": {
			"en": "Back to instance",
			"zh-CN": "返回实例",
			"zh-TW": "返回實例"
		},
		"ui.search_mods": {
			"en": "Search mods",
			"zh-CN": "搜索模组",
			"zh-TW": "搜尋模組"
		},
		"ui.vanilla_instances_cannot_load_mods_use_fabric_quilt_forge_or_neoforge": {
			"en": "Vanilla instances cannot load mods. Use Fabric, Quilt, Forge or NeoForge.",
			"zh-CN": "原版实例不能加载模组，请使用 Fabric、Quilt、Forge 或 NeoForge。",
			"zh-TW": "原版實例不能載入模組，請使用 Fabric、Quilt、Forge 或 NeoForge。"
		},
		"ui.search_modrinth_or_curseforge_for_mods_compatible_with_this_instance": {
			"en": "Search Modrinth or CurseForge for mods compatible with this instance.",
			"zh-CN": "在 Modrinth 或 CurseForge 中搜索兼容此实例的模组。",
			"zh-TW": "在 Modrinth 或 CurseForge 中搜尋相容此實例的模組。"
		},
		"ui.searching": {
			"en": "Searching…",
			"zh-CN": "搜索中…",
			"zh-TW": "搜尋中…"
		},
		"ui.no_results_2": {
			"en": "No results.",
			"zh-CN": "没有结果。",
			"zh-TW": "沒有結果。"
		},
		"ui.loading_installed_mods": {
			"en": "Loading installed mods…",
			"zh-CN": "正在加载已安装模组…",
			"zh-TW": "正在載入已安裝模組…"
		},
		"ui.no_mods_installed": {
			"en": "No mods installed.",
			"zh-CN": "尚未安装模组。",
			"zh-TW": "尚未安裝模組。"
		},
		"ui.mod_installed_restart_the_game_to_load_it": {
			"en": "Mod installed. Restart the game to load it.",
			"zh-CN": "模组已安装，重启游戏后生效。",
			"zh-TW": "模組已安裝，重啟遊戲後生效。"
		},
		"ui.mod_removed": {
			"en": "Mod removed",
			"zh-CN": "模组已删除",
			"zh-TW": "模組已刪除"
		},
		"ui.mod_enabled": {
			"en": "Mod enabled",
			"zh-CN": "模组已启用",
			"zh-TW": "模組已啟用"
		},
		"ui.mod_disabled": {
			"en": "Mod disabled",
			"zh-CN": "模组已禁用",
			"zh-TW": "模組已停用"
		},
		"ui.mod": {
			"en": "Mod",
			"zh-CN": "模组",
			"zh-TW": "模組"
		},
		"ui.enabled": {
			"en": "Enabled",
			"zh-CN": "已启用",
			"zh-TW": "已啟用"
		},
		"ui.disabled": {
			"en": "Disabled",
			"zh-CN": "已禁用",
			"zh-TW": "已停用"
		},
		"ui.enable": {
			"en": "Enable",
			"zh-CN": "启用",
			"zh-TW": "啟用"
		},
		"ui.disable": {
			"en": "Disable",
			"zh-CN": "禁用",
			"zh-TW": "停用"
		},
		"ui.delete_mod": {
			"en": "Delete mod",
			"zh-CN": "删除模组",
			"zh-TW": "刪除模組"
		},
		"ui.delete_mods": {
			"en": "Delete mods",
			"zh-CN": "删除模组",
			"zh-TW": "刪除模組"
		},
		"ui.mods_removed": {
			"en": "Mods removed",
			"zh-CN": "模组已删除",
			"zh-TW": "模組已刪除"
		},
		"ui.mods_enabled": {
			"en": "Mods enabled",
			"zh-CN": "模组已启用",
			"zh-TW": "模組已啟用"
		},
		"ui.select_all": {
			"en": "Select all",
			"zh-CN": "全选",
			"zh-TW": "全選"
		},
		"ui.mod_actions": {
			"en": "Mod actions",
			"zh-CN": "模组操作",
			"zh-TW": "模組操作"
		},
		"ui.open_folder": {
			"en": "Open folder",
			"zh-CN": "打开文件夹",
			"zh-TW": "開啟資料夾"
		},
		"ui.folder_opened": {
			"en": "Folder opened",
			"zh-CN": "已打开文件夹",
			"zh-TW": "已開啟資料夾"
		},
		"ui.change": {
			"en": "Change",
			"zh-CN": "修改",
			"zh-TW": "修改"
		},
		"ui.save": {
			"en": "Save",
			"zh-CN": "保存",
			"zh-TW": "儲存"
		},
		"ui.use_default": {
			"en": "Use default",
			"zh-CN": "使用默认值",
			"zh-TW": "使用預設值"
		},
		"ui.root_directory": {
			"en": "Root directory",
			"zh-CN": "根目录",
			"zh-TW": "根目錄"
		},
		"ui.this_launch_is_overridden_by_data_dir_or_amcl_data_dir": {
			"en": "This launch is overridden by --data-dir or AMCL_DATA_DIR.",
			"zh-CN": "本次启动由 --data-dir 或 AMCL_DATA_DIR 覆盖。",
			"zh-TW": "本次啟動由 --data-dir 或 AMCL_DATA_DIR 覆蓋。"
		},
		"ui.instances_libraries_assets_and_versions_are_stored_here_restart_amcl_web_to_apply_existing_files_are_not_moved": {
			"en": "Instances, libraries, assets and versions are stored here. Restart amcl web to apply; existing files are not moved.",
			"zh-CN": "实例、库、资源和版本都会存放在这里。重启 amcl web 后生效；不会移动已有文件。",
			"zh-TW": "實例、庫、資源和版本都會存放在這裡。重啟 amcl web 後生效；不會移動已有檔案。"
		},
		"ui.saved_restart_amcl_web_to_apply": {
			"en": "Saved. Restart amcl web to apply.",
			"zh-CN": "已保存，重启 amcl web 后生效。",
			"zh-TW": "已儲存，重啟 amcl web 後生效。"
		},
		"ui.data_directory_saved": {
			"en": "Data directory saved.",
			"zh-CN": "数据目录已保存。",
			"zh-TW": "資料目錄已儲存。"
		},
		"ui.downloads": {
			"en": "Downloads",
			"zh-CN": "下载",
			"zh-TW": "下載"
		},
		"ui.curseforge_api_key_is_not_configured": {
			"en": "CurseForge API key is not configured",
			"zh-CN": "尚未配置 CurseForge API 密钥",
			"zh-TW": "尚未配置 CurseForge API 金鑰"
		},
		"ui.curseforge_api_key": {
			"en": "CurseForge API key",
			"zh-CN": "CurseForge API 密钥",
			"zh-TW": "CurseForge API 金鑰"
		},
		"ui.required_for_curseforge_mod_search": {
			"en": "Required for CurseForge mod search.",
			"zh-CN": "CurseForge 模组搜索需要此项。",
			"zh-TW": "CurseForge 模組搜尋需要此項。"
		},
		"ui.checking_the_game_client": {
			"en": "Checking the game client",
			"zh-CN": "正在检查游戏客户端",
			"zh-TW": "正在檢查遊戲客戶端"
		},
		"ui.checking_the_logging_configuration": {
			"en": "Checking the logging configuration",
			"zh-CN": "正在检查日志配置",
			"zh-TW": "正在檢查日誌配置"
		},
		"ui.preparing_legacy_assets": {
			"en": "Preparing legacy assets",
			"zh-CN": "正在整理旧版资源",
			"zh-TW": "正在整理舊版資源"
		},
		"ui.extracting_native_libraries": {
			"en": "Extracting native libraries",
			"zh-CN": "正在解压本地库",
			"zh-TW": "正在解壓本地庫"
		},
		"ui.version_2": {
			"en": "version",
			"zh-CN": "版本",
			"zh-TW": "版本"
		},
		"ui.client": {
			"en": "client",
			"zh-CN": "客户端",
			"zh-TW": "客戶端"
		},
		"ui.libraries": {
			"en": "libraries",
			"zh-CN": "库文件",
			"zh-TW": "庫檔案"
		},
		"ui.assets": {
			"en": "assets",
			"zh-CN": "资源文件",
			"zh-TW": "資原始檔"
		},
		"ui.logging": {
			"en": "logging",
			"zh-CN": "日志配置",
			"zh-TW": "日誌配置"
		},
		"ui.natives": {
			"en": "natives",
			"zh-CN": "本地库",
			"zh-TW": "本地庫"
		},
		"ui.loader_2": {
			"en": "loader",
			"zh-CN": "加载器",
			"zh-TW": "載入器"
		},
		"ui.my_survival_world": {
			"en": "My survival world",
			"zh-CN": "我的生存世界",
			"zh-TW": "我的生存世界"
		},
		"ui.colon": {
			"en": ":",
			"zh-CN": "：",
			"zh-TW": "："
		},
		"ui.question_mark": {
			"en": "?",
			"zh-CN": "？",
			"zh-TW": "？"
		},
		"ui.select": {
			"en": "Select",
			"zh-CN": "选择",
			"zh-TW": "選擇"
		},
		"ui.builds_ellipsis": {
			"en": "builds…",
			"zh-CN": "构建…",
			"zh-TW": "建置…"
		},
		"ui.could_not_load_builds": {
			"en": "Could not load builds",
			"zh-CN": "无法加载构建",
			"zh-TW": "無法載入建置"
		},
		"ui.could_not_load_console_output": {
			"en": "Could not load console output",
			"zh-CN": "无法加载控制台输出",
			"zh-TW": "無法載入主控台輸出"
		},
		"ui.versions_unit": {
			"en": "versions",
			"zh-CN": "个版本",
			"zh-TW": "個版本"
		},
		"ui.results_unit": {
			"en": "results",
			"zh-CN": "个结果",
			"zh-TW": "個結果"
		},
		"ui.selected_unit": {
			"en": "selected",
			"zh-CN": "项已选择",
			"zh-TW": "項已選擇"
		},
		"ui.installed_unit": {
			"en": "installed",
			"zh-CN": "个已安装",
			"zh-TW": "個已安裝"
		},
		"ui.mods_unit": {
			"en": "mods",
			"zh-CN": "个模组",
			"zh-TW": "個模組"
		},
		"ui.active_unit": {
			"en": "active",
			"zh-CN": "个进行中",
			"zh-TW": "個進行中"
		},
		"ui.files_unit": {
			"en": "files",
			"zh-CN": "个文件",
			"zh-TW": "個檔案"
		},
		"ui.builds_unit": {
			"en": "builds",
			"zh-CN": "个构建",
			"zh-TW": "個建置"
		},
		"ui.installations_unit": {
			"en": "installations",
			"zh-CN": "个安装",
			"zh-TW": "個安裝"
		},
		"ui.ready_unit": {
			"en": "ready to play",
			"zh-CN": "个可启动",
			"zh-TW": "個可啟動"
		},
		"ui.page_prefix": {
			"en": "Page",
			"zh-CN": "第",
			"zh-TW": "第"
		},
		"ui.page_suffix": {
			"en": "",
			"zh-CN": "页",
			"zh-TW": "頁"
		},
		"ui.delete_this_instance": {
			"en": "Delete this instance?",
			"zh-CN": "删除这个实例？",
			"zh-TW": "刪除這個實例？"
		},
		"ui.remove_this_account": {
			"en": "Remove this account?",
			"zh-CN": "移除这个账户？",
			"zh-TW": "移除這個帳戶？"
		},
		"ui.delete_selected_mods": {
			"en": "Delete selected mods?",
			"zh-CN": "删除选中的模组？",
			"zh-TW": "刪除選取的模組？"
		},
		"ui.this_removes_instance": {
			"en": "This removes the instance from the launcher.",
			"zh-CN": "这会从启动器中移除该实例。",
			"zh-TW": "這會從啟動器中移除該實例。"
		},
		"ui.local_files_untouched": {
			"en": "The local game files are not touched.",
			"zh-CN": "本地游戏文件不会被修改。",
			"zh-TW": "本機遊戲檔案不會被修改。"
		},
		"ui.file_removed": {
			"en": "The file is removed from the instance.",
			"zh-CN": "文件会从实例中移除。",
			"zh-TW": "檔案會從實例中移除。"
		},
		"ui.main_navigation": {
			"en": "Main",
			"zh-CN": "主导航",
			"zh-TW": "主導覽"
		},
		"ui.sidebar_navigation": {
			"en": "Sidebar",
			"zh-CN": "侧边栏",
			"zh-TW": "側邊欄"
		},
		"ui.change_data_directory": {
			"en": "Change data directory",
			"zh-CN": "更改数据目录",
			"zh-TW": "變更資料目錄"
		},
		"ui.acovia_minecraft_launcher": {
			"en": "ACOVIA MINECRAFT LAUNCHER",
			"zh-CN": "ACOVIA MINECRAFT 启动器",
			"zh-TW": "ACOVIA MINECRAFT 啟動器"
		},
		"ui.default_badge": {
			"en": "default",
			"zh-CN": "默认",
			"zh-TW": "預設"
		},
		"ui.memory_auto_max": {
			"en": "0 = automatic, no -Xmx.",
			"zh-CN": "0 = 自动，不添加 -Xmx。",
			"zh-TW": "0 = 自動，不加入 -Xmx。"
		},
		"ui.memory_auto_min": {
			"en": "0 = automatic, no -Xms.",
			"zh-CN": "0 = 自动，不添加 -Xms。",
			"zh-TW": "0 = 自動，不加入 -Xms。"
		},
		"ui.import": {
			"en": "Import",
			"zh-CN": "导入",
			"zh-TW": "匯入"
		},
		"ui.choose_file": {
			"en": "Choose file",
			"zh-CN": "选择文件",
			"zh-TW": "選擇檔案"
		},
		"ui.no_file_selected": {
			"en": "No file selected",
			"zh-CN": "未选择文件",
			"zh-TW": "未選擇檔案"
		}
	};


	function normalizeLang(value) {
		if (value === "zh") {
			return "zh-CN";
		}
		if (value === "zh-CN" || value === "zh-TW" || value === "en") {
			return value;
		}
		return "en";
	}

	var lang = "en";
	try {
		var stored = localStorage.getItem(STORAGE_KEY);
		if (stored) {
			lang = normalizeLang(stored);
		}
	} catch (error) {
		/* ignore */
	}

	function i18conv(key) {
		if (key == null || key === "") {
			return key;
		}
		var entry = i18List[key];
		if (!entry) {
			return key;
		}
		return entry[lang] != null ? entry[lang] : (entry.en != null ? entry.en : key);
	}

	function applyStatic(rootNode) {
		var node = rootNode || document;
		node.querySelectorAll("[data-i18n]").forEach(function (element) {
			element.textContent = i18conv(element.getAttribute("data-i18n"));
		});
		[
			["data-i18n-placeholder", "placeholder"],
			["data-i18n-title", "title"],
			["data-i18n-aria-label", "aria-label"]
		].forEach(function (pair) {
			node.querySelectorAll("[" + pair[0] + "]").forEach(function (element) {
				element.setAttribute(pair[1], i18conv(element.getAttribute(pair[0])));
			});
		});
	}

	function setLang(value) {
		lang = normalizeLang(value);
		root.lang = lang;
		try {
			localStorage.setItem(STORAGE_KEY, lang);
		} catch (error) {
			/* ignore */
		}
		applyStatic(document);
		document.dispatchEvent(new CustomEvent("amcl:lang", { detail: { lang: lang } }));
	}

	window.i18List = i18List;
	window.amclI18n = {
		get lang() {
			return lang;
		},
		conv: i18conv,
		list: i18List,
		applyStatic: applyStatic,
		setLang: setLang
	};

	root.lang = lang;
	document.addEventListener("DOMContentLoaded", function () {
		applyStatic(document);
	});
})();
