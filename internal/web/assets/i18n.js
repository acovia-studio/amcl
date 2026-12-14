(function () {
	"use strict";

	var STORAGE_KEY = "amcl-lang";
	var root = document.documentElement;

	var zh = {
		"Skip to content": "跳到主要内容",
		"Menu": "菜单",
		"Toggle theme": "切换主题",
		"Language": "语言",
		"Overview": "概览",
		"Instances": "实例",
		"Versions": "版本",
		"Accounts": "账户",
		"Settings": "设置",
		"Connecting": "连接中",
		"Live": "实时",
		"Reconnecting": "重连中",
		"Workspace": "工作区",
		"Data directory": "数据目录",
		"local only": "仅本地",
		"Loading…": "加载中…",
		"No instances yet": "还没有实例",
		"Dialog": "对话框",
		"Close": "关闭",
		"Acovia MC Launcher": "Acovia MC 启动器",
		"Launcher": "启动器",
		"Event stream": "事件流",
		"Loading": "加载中",
		"Reading the local launcher state…": "正在读取本地启动器状态…",
		"The Acovia MC Launcher web console needs JavaScript.": "Acovia MC 启动器 Web 控制台需要 JavaScript。",

		"Keep instances ready, install versions and launch Minecraft Java Edition from one local console.":
			"管理实例、安装版本，并在一个本地控制台里启动 Minecraft Java 版。",
		"New instance": "新建实例",
		"Running": "运行中",
		"Java": "Java",
		"{n} ready to play": "{n} 个可启动",
		"{n} installations detected": "已检测到 {n} 个安装",
		"{n} installations": "{n} 个安装",
		"game processes": "个游戏进程",
		"nothing running": "当前没有运行中的游戏",
		"installations detected": "个已检测安装",
		"set a Java path": "请设置 Java 路径",
		"add an offline account": "添加离线账户",
		"default: {name}": "默认：{name}",
		"no default account": "没有默认账户",
		"Quick launch": "快速启动",
		"All instances →": "全部实例 →",
		"Recent activity": "最近活动",
		"Latest job →": "最新任务 →",
		"No activity yet": "还没有活动",
		"Installs, launches and sign-ins will appear here.": "安装、启动和登录记录会显示在这里。",
		"Create an instance, pick a Minecraft version and install it. The launcher downloads the client, libraries and assets for you.":
			"创建一个实例，选择 Minecraft 版本并安装。启动器会自动下载客户端、库和资源文件。",
		"Create instance": "创建实例",
		"Library": "实例库",
		"Each instance has its own game directory, account, Java runtime and memory settings.":
			"每个实例都有自己的游戏目录、账户、Java 运行时和内存设置。",

		"running": "运行中",
		"installed": "已安装",
		"done": "完成",
		"failed": "失败",
		"cancelled": "已取消",
		"stopped": "已停止",
		"queued": "排队中",
		"succeeded": "成功",
		"unknown": "未知",

		"Install": "安装",
		"Launch": "启动",
		"Sign in": "登录",
		"Task": "任务",
		"Tasks": "任务",
		"Ongoing": "进行中",
		"Recent": "最近",
		"{n} active": "{n} 个进行中",
		"No tasks are running.": "当前没有进行中的任务。",
		"Installs, downloads and sign-ins appear here while they are running.": "安装、下载和登录任务会在进行时显示在这里。",
		"Running and recent installs, downloads and sign-ins.": "正在运行和最近的安装、下载与登录任务。",
		"Target": "目标",
		"Started": "开始时间",
		"Progress": "进度",
		"{done}/{total} files": "{done}/{total} 个文件",
		"Stop": "停止",
		"Console": "控制台",
		"Edit": "编辑",
		"Delete": "删除",

		"Instance not found": "找不到实例",
		"Instance": "实例",
		"This instance does not exist or has been deleted.": "该实例不存在或已被删除。",
		"Back to instances": "返回实例列表",
		"Back to overview": "返回概览",
		"Status": "状态",
		"Minecraft": "Minecraft",
		"Loader": "加载器",
		"Account": "账户",
		"Memory": "内存",
		"Window": "窗口",
		"Server": "服务器",
		"Game directory": "游戏目录",
		"none": "无",
		"not set": "未设置",
		"auto-detect": "自动检测",
		"default account": "默认账户",
		"min": "最小",
		"never": "从未",
		"Clear": "清空",
		"Top": "首行",
		"Bottom": "尾行",
		"Search output": "搜索输出",
		"Cancel": "取消",
		"Loading output…": "正在加载输出…",
		"No console output yet. Install or launch the instance to see logs.":
			"还没有控制台输出。安装或启动实例后可查看日志。",
		"No console output was recorded.": "没有记录到控制台输出。",

		"Mojang manifest": "Mojang 版本清单",
		"Version": "版本",
		"Type": "类型",
		"Released": "发布时间",
		"Refresh": "刷新",
		"Search versions": "搜索版本",
		"Show snapshots and old versions": "显示快照和旧版本",
		"{n} versions": "{n} 个版本",
		"Could not load versions": "无法加载版本列表",
		"Try again": "重试",
		"Loading the version manifest…": "正在加载版本清单…",
		"Choose a release or snapshot and turn it into an instance with the loader of your choice.":
			"选择一个正式版或快照，并用你需要的加载器创建实例。",
		"release": "正式版",
		"snapshot": "快照",
		"old_beta": "旧 Beta",
		"old_alpha": "旧 Alpha",
		"offline": "离线",
		"microsoft": "Microsoft",

		"Identity": "身份",
		"The selected account supplies the player name, UUID and access token when the game starts.":
			"启动游戏时会使用所选账户的玩家名、UUID 和访问令牌。",
		"Offline account": "离线账户",
		"Microsoft sign-in": "Microsoft 登录",
		"default": "默认",
		"ready": "就绪",
		"token expired": "令牌已过期",
		"Use as default": "设为默认",
		"Remove": "移除",
		"No accounts yet": "还没有账户",
		"Offline accounts work immediately. Microsoft accounts use the device-code flow and can join online-mode servers.":
			"离线账户可直接使用。Microsoft 账户通过设备码登录，可加入正版验证服务器。",
		"Add offline account": "添加离线账户",
		"Sign in with Microsoft": "使用 Microsoft 登录",
		"Microsoft client id": "Microsoft 客户端 ID",
		"Configured. Device-code sign-in is ready.": "已配置，设备码登录可用。",
		"Not configured. Add an Azure public client id in Settings before signing in with Microsoft.":
			"尚未配置。请先在设置中填写 Azure 公共客户端 ID，再使用 Microsoft 登录。",

		"Download sources, Java runtime and the Microsoft application used for device-code sign-in.":
			"下载源、Java 运行时，以及用于设备码登录的 Microsoft 应用。",
		"Runtime": "运行时",
		"Saved in config.json": "保存在 config.json",
		"Java executable": "Java 可执行文件",
		"Leave empty to select the lowest compatible Java automatically.":
			"留空时会自动选择满足要求的最低 Java 版本。",
		"Download source": "下载源",
		"Mojang (official)": "Mojang（官方）",
		"BMCLAPI (China mirror)": "BMCLAPI（中国镜像）",
		"Mirror for the version manifest, libraries and assets.":
			"用于版本清单、库文件和资源文件的镜像。",
		"Download concurrency": "下载并发数",
		"Download retries": "下载重试次数",
		"Azure public client id": "Azure 公共客户端 ID",
		"Required for Microsoft device-code sign-in.": "Microsoft 设备码登录需要此项。",
		"Web address": "Web 地址",
		"Web port": "Web 端口",
		"Restart amcl web to apply.": "重启 amcl web 后生效。",
		"Save settings": "保存设置",
		"Detected Java": "已检测的 Java",
		"Vendor": "供应商",
		"Use": "使用",
		"In use": "正在使用",
		"No Java installation detected. Install Java 17 or newer, or set a path manually.":
			"没有检测到 Java。请安装 Java 17 或更高版本，或手动填写路径。",
		"Settings saved": "设置已保存",
		"Java path selected; save settings to apply": "已选择 Java 路径，保存设置后生效。",

		"Delete instance": "删除实例",
		"Delete {name}? This removes the instance from the launcher.":
			"删除 {name}？这会从启动器中移除该实例。",
		"Also delete the game directory": "同时删除游戏目录",
		"Player name": "玩家名",
		"Offline mode works on servers that do not verify accounts.":
			"离线模式适用于不验证账户的服务器。",
		"Add account": "添加账户",
		"Also saved in Settings for later sign-ins.": "也会保存到设置中供以后登录使用。",
		"The launcher will request a device code. Open the Microsoft page, enter the code and approve the sign-in.":
			"启动器会请求设备码。请在 Microsoft 页面输入代码并确认登录。",
		"Start sign-in": "开始登录",
		"Open the link below and enter this code:": "打开下面的链接并输入此代码：",
		"Waiting for Microsoft…": "正在等待 Microsoft…",
		"Remove account": "移除账户",
		"Remove {name} from this launcher? The local game files are not touched.":
			"从启动器中移除 {name}？本地游戏文件不会被删除。",
		"Name": "名称",
		"Minecraft version": "Minecraft 版本",
		"Pick a release from the version list.": "从版本列表中选择一个正式版。",
		"Select version": "选择版本",
		"Select Minecraft version": "选择 Minecraft 版本",
		"Select {loader} version": "选择 {loader} 版本",
		"Select account": "选择账户",
		"Select Java": "选择 Java",
		"Select download source": "选择下载源",
		"Select language": "选择语言",
		"English": "英文",
		"Search accounts": "搜索账户",
		"Search Java installations": "搜索 Java 安装",
		"Custom value": "自定义值",
		"Custom Java path": "自定义 Java 路径",
		"Auto-detect": "自动检测",
		"Search": "搜索",
		"Search builds": "搜索构建",
		"Stable": "稳定",
		"Unstable": "不稳定",
		"No results": "没有匹配结果",
		"Vanilla": "原版",
		"Loader version": "加载器版本",
		"Vanilla needs no loader version.": "原版不需要加载器版本。",
		"Bundled with Vanilla": "随原版提供",
		"Unavailable": "不可用",
		"Loading {loader} builds…": "正在加载 {loader} 构建…",
		"{n} builds available": "有 {n} 个构建",
		"No builds found for this version.": "此版本没有可用构建。",
		"Could not load builds: {error}": "无法加载构建：{error}",
		"Maximum memory (MiB)": "最大内存（MiB）",
		"Initial memory (MiB)": "初始内存（MiB）",
		"Window width": "窗口宽度",
		"Window height": "窗口高度",
		"Optional. The client joins this address after start.": "可选。启动后客户端会加入此地址。",
		"Use default account": "使用默认账户",
		"Start fullscreen": "启动时全屏",
		"Save changes": "保存更改",
		"Name and Minecraft version are required.": "名称和 Minecraft 版本为必填项。",
		"Choose a loader version or switch to Vanilla.": "请选择加载器版本，或切换到原版。",

		"Install started": "安装已开始",
		"Launch started": "启动已开始",
		"Add an account before launching": "启动前请先添加账户",
		"Stop requested": "已请求停止",
		"Instance deleted": "实例已删除",
		"Task cancelled": "任务已取消",
		"State refreshed": "状态已刷新",
		"Default account changed": "默认账户已更改",
		"Offline account added": "离线账户已添加",
		"Account removed": "账户已移除",
		"Microsoft account added": "Microsoft 账户已添加",
		"Instance updated": "实例已更新",
		"Instance created": "实例已创建",
		"Could not reach the launcher": "无法连接启动器",
		"Retry": "重试",
		"Could not load versions: {error}": "无法加载版本：{error}",
		"Could not load console output: {error}": "无法加载控制台输出：{error}",
		"Job not found": "找不到任务",
		"This task is no longer available.": "该任务已不可用。",
		"Activity": "活动",
		"Open instance": "打开实例",
		"Cancel task": "取消任务",
		"Mods": "模组",
		"Update": "更新",
		"Check updates": "检查更新",
		"Check update": "检查更新",
		"Update mods": "更新模组",
		"Update started": "更新已开始",
		"Checking…": "检查中…",
		"All mods are up to date.": "所有模组都是最新版本。",
		"Select the mods to update.": "选择要更新的模组。",
		"Also update required dependencies": "同时更新必需依赖",
		"Select at least one mod.": "至少选择一个模组。",
		"Mods updated. Restart the game to load them.": "模组已更新，重启游戏后生效。",
		"Installed mods": "已安装模组",
		"Add mods": "添加模组",
		"Mods disabled": "模组不可用",
		"Back": "返回",
		"General": "通用",
		"Instance settings": "实例设置",
		"Previous": "上一页",
		"Next": "下一页",
		"Page {page} / {pages}": "第 {page} / {pages} 页",
		"{n} results": "{n} 个结果",
		"Back to instance": "返回实例",
		"Search mods": "搜索模组",
		"Vanilla instances cannot load mods. Use Fabric, Quilt, Forge or NeoForge.":
			"原版实例不能加载模组，请使用 Fabric、Quilt、Forge 或 NeoForge。",
		"Search Modrinth or CurseForge for mods compatible with this instance.":
			"在 Modrinth 或 CurseForge 中搜索兼容此实例的模组。",
		"Searching…": "搜索中…",
		"No results.": "没有结果。",
		"Loading installed mods…": "正在加载已安装模组…",
		"No mods installed.": "尚未安装模组。",
		"{n} installed": "已安装 {n} 个",
		"Mod installed. Restart the game to load it.": "模组已安装，重启游戏后生效。",
		"Mod removed": "模组已删除",
		"Mod enabled": "模组已启用",
		"Mod disabled": "模组已禁用",
		"Mod": "模组",
		"Enabled": "已启用",
		"Disabled": "已禁用",
		"Enable": "启用",
		"Disable": "禁用",
		"Delete mod": "删除模组",
		"Delete mods": "删除模组",
		"Mods removed": "模组已删除",
		"Mods enabled": "模组已启用",
		"Mods disabled": "模组已禁用",
		"Select all": "全选",
		"{n} selected": "已选择 {n} 个",
		"Select {name}": "选择 {name}",
		"Mod actions": "模组操作",
		"{n} mods": "{n} 个模组",
		"Open folder": "打开文件夹",
		"Folder opened": "已打开文件夹",
		"Change": "修改",
		"Save": "保存",
		"Use default": "使用默认值",
		"Root directory": "根目录",
		"Default: {path}": "默认：{path}",
		"This launch is overridden by --data-dir or AMCL_DATA_DIR.": "本次启动由 --data-dir 或 AMCL_DATA_DIR 覆盖。",
		"Instances, libraries, assets and versions are stored here. Restart amcl web to apply; existing files are not moved.":
			"实例、库、资源和版本都会存放在这里。重启 amcl web 后生效；不会移动已有文件。",
		"Saved. Restart amcl web to apply.": "已保存，重启 amcl web 后生效。",
		"Data directory saved.": "数据目录已保存。",
		"Downloads": "下载",
		"Delete {name}? The file is removed from the instance.": "删除 {name}？文件会从实例中移除。",
		"CurseForge API key is not configured": "尚未配置 CurseForge API 密钥",
		"CurseForge API key": "CurseForge API 密钥",
		"Required for CurseForge mod search.": "CurseForge 模组搜索需要此项。",
		"Fetching Minecraft {version}": "正在获取 Minecraft {version}",
		"Checking the game client": "正在检查游戏客户端",
		"Checking {n} library files": "正在检查 {n} 个库文件",
		"Checking the logging configuration": "正在检查日志配置",
		"Preparing legacy assets": "正在整理旧版资源",
		"Downloading asset index {id}": "正在下载资源索引 {id}",
		"Downloading {name}": "正在下载 {name}",
		"Running {name} installer": "正在运行 {name} 安装器",
		"Extracting native libraries": "正在解压本地库",
		"{name} installed": "{name} 安装完成",
		"version": "版本",
		"client": "客户端",
		"libraries": "库文件",
		"assets": "资源文件",
		"logging": "日志配置",
		"natives": "本地库",
		"loader": "加载器",
		"My survival world": "我的生存世界"
	};

	function escapeRegex(value) {
		return value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
	}

	var patterns = [];
	Object.keys(zh).forEach(function (key) {
		if (key.indexOf("{") === -1) {
			return;
		}
		var names = [];
		var source = "";
		key.split(/(\{\w+\})/g).forEach(function (part) {
			if (/^\{\w+\}$/.test(part)) {
				names.push(part.slice(1, -1));
				source += "(.+?)";
			} else {
				source += escapeRegex(part);
			}
		});
		patterns.push({ regex: new RegExp("^" + source + "$"), names: names, template: zh[key] });
	});
	patterns.sort(function (left, right) {
		return right.regex.source.length - left.regex.source.length;
	});

	var textOriginals = new Map();
	var attributeOriginals = new Map();

	var lang = "en";
	try {
		var stored = localStorage.getItem(STORAGE_KEY);
		if (stored === "zh-CN" || stored === "en") {
			lang = stored;
		}
	} catch (error) {
		/* ignore */
	}

	function substitute(template, values) {
		if (!values) {
			return template;
		}
		return template.replace(/\{(\w+)\}/g, function (_, name) {
			return values[name] == null ? "{" + name + "}" : String(values[name]);
		});
	}

	function patternTranslate(text) {
		for (var index = 0; index < patterns.length; index += 1) {
			var pattern = patterns[index];
			var match = text.match(pattern.regex);
			if (!match) {
				continue;
			}
			var values = {};
			pattern.names.forEach(function (name, nameIndex) {
				values[name] = match[nameIndex + 1];
			});
			return substitute(pattern.template, values);
		}
		return "";
	}

	function translate(text, values) {
		if (text == null || text === "") {
			return text;
		}
		if (lang !== "zh-CN") {
			return substitute(text, values);
		}
		if (Object.prototype.hasOwnProperty.call(zh, text)) {
			return substitute(zh[text], values);
		}
		if (values) {
			return substitute(text, values);
		}
		var patterned = patternTranslate(text);
		return patterned || text;
	}

	function shouldSkip(element) {
		if (!element) {
			return false;
		}
		var tag = element.tagName;
		if (tag === "SCRIPT" || tag === "STYLE" || tag === "PRE" || tag === "CODE" || tag === "TEXTAREA") {
			return true;
		}
		return element.closest ? Boolean(element.closest("[data-no-i18n]")) : false;
	}

	function translateTextNodes(rootNode) {
		var walker = document.createTreeWalker(rootNode, NodeFilter.SHOW_TEXT, null);
		var nodes = [];
		while (walker.nextNode()) {
			nodes.push(walker.currentNode);
		}
		nodes.forEach(function (node) {
			if (shouldSkip(node.parentElement)) {
				return;
			}
			var raw = node.nodeValue;
			if (!raw || !raw.trim()) {
				return;
			}
			var translated = translate(raw.trim());
			if (translated === raw.trim()) {
				return;
			}
			if (!textOriginals.has(node)) {
				textOriginals.set(node, raw);
			}
			var leading = raw.match(/^\s*/)[0];
			var trailing = raw.match(/\s*$/)[0];
			node.nodeValue = leading + translated + trailing;
		});
	}

	function translateAttributes(rootNode) {
		var elements = rootNode.querySelectorAll("[placeholder], [title], [aria-label]");
		elements.forEach(function (element) {
			if (shouldSkip(element)) {
				return;
			}
			["placeholder", "title", "aria-label"].forEach(function (name) {
				var value = element.getAttribute(name);
				if (!value) {
					return;
				}
				var translated = translate(value);
				if (translated === value) {
					return;
				}
				var key = element;
				var originals = attributeOriginals.get(key);
				if (!originals) {
					originals = {};
					attributeOriginals.set(key, originals);
				}
				if (!Object.prototype.hasOwnProperty.call(originals, name)) {
					originals[name] = value;
				}
				element.setAttribute(name, translated);
			});
		});
	}

	function restoreOriginals() {
		textOriginals.forEach(function (value, node) {
			if (node.isConnected) {
				node.nodeValue = value;
			}
		});
		textOriginals.clear();
		attributeOriginals.forEach(function (values, element) {
			if (!element.isConnected) {
				return;
			}
			Object.keys(values).forEach(function (name) {
				element.setAttribute(name, values[name]);
			});
		});
		attributeOriginals.clear();
	}

	function pruneOriginals() {
		textOriginals.forEach(function (value, node) {
			if (!node.isConnected) {
				textOriginals.delete(node);
			}
		});
		attributeOriginals.forEach(function (value, element) {
			if (!element.isConnected) {
				attributeOriginals.delete(element);
			}
		});
	}

	function apply(rootNode) {
		var node = rootNode || document.body;
		if (!node) {
			return;
		}
		pruneOriginals();
		translateTextNodes(node);
		translateAttributes(node);
	}

	function translateHTML(html) {
		var template = document.createElement("template");
		template.innerHTML = html;
		apply(template.content);
		return template.content;
	}

	function setLang(value) {
		lang = value === "zh-CN" ? "zh-CN" : "en";
		root.lang = lang;
		try {
			localStorage.setItem(STORAGE_KEY, lang);
		} catch (error) {
			/* ignore */
		}
		restoreOriginals();
		apply(document.body);
		document.dispatchEvent(new CustomEvent("amcl:lang", { detail: { lang: lang } }));
	}

	window.amclI18n = {
		get lang() {
			return lang;
		},
		t: translate,
		html: translateHTML,
		apply: apply,
		setLang: setLang
	};

	root.lang = lang;
	document.addEventListener("DOMContentLoaded", function () {
		apply(document.body);
	});
})();
