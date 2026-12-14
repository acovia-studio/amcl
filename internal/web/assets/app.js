(function () {
	"use strict";

	var i18n = window.amclI18n || {
		t: function (value) { return value; },
		html: function (value) {
			var template = document.createElement("template");
			template.innerHTML = value;
			return template.content;
		},
		apply: function () { },
		lang: "en"
	};
	var t = i18n.t;
	var tHTML = i18n.html;

	var DEFAULTS = { memory: 2048, minMemory: 512, width: 854, height: 480 };
	var LOADERS = ["vanilla", "fabric", "quilt", "forge", "neoforge"];
	var MIRRORS = [
		{ value: "mojang", label: "Mojang (official)" },
		{ value: "bmclapi", label: "BMCLAPI (China mirror)" }
	];

	/* ---------------------------------------------------------------------
	 * state
	 * ------------------------------------------------------------------- */

	var state = {
		data: null,
		versions: null,
		versionsAll: false,
		versionsLoading: false,
		versionsError: "",
		versionsPromise: null,
		loaderCache: new Map(),
		loaderOptions: [],
		loaderContext: null,
		picker: null,
		selectPopover: null,
		jobs: new Map(),
		logs: new Map(),
		active: { name: "overview" },
		lastRoute: "",
		live: false,
		versionQuery: "",
		consoleQuery: "",
		consoleMatchIndex: 0,
		modProvider: "modrinth",
		modInstance: "",
		modQuery: "",
		modResults: null,
		modLoading: false,
		modError: "",
		modOffset: 0,
		modTotal: 0,
		modLimit: 20,
		installedMods: new Map(),
		modUpdates: new Map(),
		pendingModUpdates: null,
		modSelected: new Set(),
		modSelectionInstance: "",
		loginJob: "",
		loginTimer: 0,
		refreshPromise: null,
		refreshQueued: false
	};

	var ICONS = {
		play: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><path d="M8 5.5v13l11-6.5-11-6.5Z"/></svg>',
		stop: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="6" y="6" width="12" height="12" rx="1"/></svg>',
		console: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="m7 9 3 3-3 3M13 15h4"/></svg>',
		edit: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M4 20h4L19 9a2.8 2.8 0 0 0-4-4L4 16v4Z"/><path d="m13.5 6.5 4 4"/></svg>',
		trash: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M4 7h16M9 7V5h6v2m-8 0 1 13h8l1-13"/></svg>',
		refresh: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M20 11a8 8 0 1 0-2 6M20 5v6h-6"/></svg>',
		plus: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><path d="M12 5v14M5 12h14"/></svg>',
		external: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M14 5h5v5M19 5l-7 7M9 5H5v14h14v-4"/></svg>',
		check: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m5 13 4 4L19 7"/></svg>',
		cancel: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><path d="m6 6 12 12M18 6 6 18"/></svg>',
		more: '<svg viewBox="0 0 24 24" fill="currentColor" stroke="none"><circle cx="12" cy="5" r="1.8"/><circle cx="12" cy="12" r="1.8"/><circle cx="12" cy="19" r="1.8"/></svg>'
	};

	/* ---------------------------------------------------------------------
	 * helpers
	 * ------------------------------------------------------------------- */

	function $(selector, root) {
		return (root || document).querySelector(selector);
	}

	function $$(selector, root) {
		return Array.from((root || document).querySelectorAll(selector));
	}

	function escapeHTML(value) {
		return String(value == null ? "" : value).replace(/[&<>"']/g, function (char) {
			switch (char) {
				case "&": return "&amp;";
				case "<": return "&lt;";
				case ">": return "&gt;";
				case '"': return "&quot;";
				default: return "&#39;";
			}
		});
	}

	function attr(value) {
		return escapeHTML(value);
	}

	function matchesSearch(value, query) {
		var needle = String(query || "").trim().toLowerCase();
		if (!needle) {
			return true;
		}
		return String(value == null ? "" : value).toLowerCase().indexOf(needle) !== -1;
	}

	function filterItems(items, query, fields) {
		var needle = String(query || "").trim();
		if (!needle) {
			return items;
		}
		return items.filter(function (item) {
			return fields.some(function (field) {
				return matchesSearch(item[field], needle);
			});
		});
	}

	function linkedSentence(sentence, linkText, href) {
		var escaped = escapeHTML(sentence);
		var label = escapeHTML(linkText);
		return escaped.replace(label, '<a href="' + attr(href) + '">' + label + "</a>");
	}

	function initial(value) {
		var match = String(value || "").trim().match(/[a-z0-9]/i);
		return match ? match[0].toUpperCase() : "M";
	}

	function api(path, options) {
		var settings = Object.assign({ headers: { "Content-Type": "application/json" } }, options || {});
		if (settings.body && typeof settings.body !== "string") {
			settings.body = JSON.stringify(settings.body);
		}
		return fetch(path, settings).then(function (response) {
			return response.text().then(function (text) {
				var data = null;
				if (text) {
					try {
						data = JSON.parse(text);
					} catch (error) {
						data = { error: text };
					}
				}
				if (!response.ok) {
					throw new Error(data && data.error ? data.error : response.statusText || ("HTTP " + response.status));
				}
				return data;
			});
		});
	}

	function toast(message, type) {
		var container = $("#toasts");
		if (!container) {
			return;
		}
		var item = document.createElement("div");
		item.className = "toast " + (type || "");
		item.textContent = message;
		i18n.apply(item);
		container.appendChild(item);
		window.setTimeout(function () {
			item.style.opacity = "0";
			item.style.transform = "translateY(6px)";
			window.setTimeout(function () {
				item.remove();
			}, 180);
		}, type === "error" ? 6000 : 3600);
	}

	function pad2(value) {
		return String(value).padStart(2, "0");
	}

	function formatTime(value) {
		if (!value) {
			return "never";
		}
		var date = new Date(value);
		if (isNaN(date.getTime())) {
			return String(value);
		}
		return date.getFullYear() + "-" + pad2(date.getMonth() + 1) + "-" + pad2(date.getDate()) +
			" " + pad2(date.getHours()) + ":" + pad2(date.getMinutes());
	}

	function formatDate(value) {
		if (!value) {
			return "—";
		}
		var date = new Date(value);
		if (isNaN(date.getTime())) {
			return String(value).slice(0, 10);
		}
		return date.getUTCFullYear() + "-" + pad2(date.getUTCMonth() + 1) + "-" + pad2(date.getUTCDate());
	}

	function formatBytes(value) {
		value = Number(value) || 0;
		if (value <= 0) {
			return "0 B";
		}
		var units = ["B", "KiB", "MiB", "GiB", "TiB"];
		var index = 0;
		while (value >= 1024 && index < units.length - 1) {
			value /= 1024;
			index += 1;
		}
		return (index === 0 ? value.toFixed(0) : value.toFixed(1)) + " " + units[index];
	}

	function isInstalled(instance) {
		return Boolean(instance && (instance.installed || instance.installed_at));
	}

	function isRunning(instance) {
		if (!instance) {
			return false;
		}
		if (instance.running) {
			return true;
		}
		var job = latestJobFor(instance.id);
		return Boolean(job && job.kind === "launch" && (job.status === "running" || job.status === "queued"));
	}

	function instanceById(id) {
		if (!state.data) {
			return null;
		}
		return state.data.instances.find(function (instance) {
			return instance.id === id;
		}) || null;
	}

	function accountById(id) {
		if (!state.data) {
			return null;
		}
		return state.data.accounts.find(function (account) {
			return account.id === id;
		}) || null;
	}

	function sortedJobs() {
		var jobs = Array.from(state.jobs.values());
		jobs.sort(function (left, right) {
			return new Date(right.started_at).getTime() - new Date(left.started_at).getTime();
		});
		return jobs;
	}

	function latestJobFor(instanceID) {
		var jobs = sortedJobs().filter(function (job) {
			return job.instance_id === instanceID;
		});
		return jobs.length ? jobs[0] : null;
	}

	function statusBadge(status) {
		var map = {
			running: "badge-accent",
			queued: "badge-warning",
			succeeded: "badge-success",
			failed: "badge-danger",
			cancelled: "badge-warning",
			stopped: "badge-warning"
		};
		return '<span class="badge ' + (map[status] || "badge-muted") + '">' + escapeHTML(statusLabel(status)) + "</span>";
	}

	function statusLabel(status) {
		return status === "succeeded" ? "done" : (status || "unknown");
	}

	function runningBadge(instance) {
		return isRunning(instance) ? '<span class="badge badge-success">running</span>' : "";
	}

	function jobLabel(kind) {
		switch (kind) {
			case "install": return "Install";
			case "mod": return "Mod";
			case "mod-update": return "Update";
			case "launch": return "Launch";
			case "login": return "Sign in";
			default: return kind || "Task";
		}
	}

	function progressPercent(job) {
		if (job && job.status === "succeeded") {
			return 100;
		}
		var progress = job && job.progress ? job.progress : {};
		return Math.max(0, Math.min(100, Number(progress.percent) || 0));
	}

	function consoleEmptyHTML(text) {
		return '<div class="console-line console-empty">' + escapeHTML(text) + "</div>";
	}

	function consoleHTML(job, cancelable) {
		var jobID = job ? job.id : "";
		var status = job ? ' <span data-job-status="' + attr(job.id) + '">' + statusBadge(job.status) + "</span>" : "";
		var cancel = "";
		if (cancelable && job && (job.status === "running" || job.status === "queued")) {
			cancel = '<button class="btn btn-sm" type="button" data-action="cancel-job" data-id="' + attr(job.id) + '">' + ICONS.cancel + "Cancel</button>";
		}
		var empty = t(job ? "Loading output…" : "No console output yet. Install or launch the instance to see logs.");
		return '<div class="console-card">' +
			'<div class="console-head">' +
				'<span class="console-title"><span class="live-dot"></span>Console' + status + "</span>" +
				'<div class="console-tools">' +
					'<button class="btn btn-sm" type="button" data-action="console-top">Top</button>' +
					'<button class="btn btn-sm" type="button" data-action="console-bottom">Bottom</button>' +
					'<button class="btn btn-sm" type="button" data-action="clear-console">Clear</button>' +
					cancel +
				"</div>" +
			"</div>" +
			'<div class="console" data-log="' + attr(jobID) + '" data-no-i18n>' + consoleEmptyHTML(empty) + "</div>" +
			'<div class="console-footer">' +
				'<label class="console-search">' +
					'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><circle cx="11" cy="11" r="6.5"/><path d="m16 16 4 4"/></svg>' +
					'<input id="console-search" type="search" placeholder="Search output" value="' + attr(state.consoleQuery) + '">' +
				"</label>" +
				'<span class="console-match-count" id="console-match-count"></span>' +
			"</div>" +
		"</div>";
	}

	function progressParts(job, includeBytes) {
		var progress = job && job.progress ? job.progress : {};
		var parts = [];
		if (progress.files_total) {
			parts.push(progress.files_done + "/" + progress.files_total + " files");
		}
		if (includeBytes && progress.total) {
			parts.push(formatBytes(progress.done) + "/" + formatBytes(progress.total));
		}
		if (progress.bytes_per_sec) {
			parts.push(formatBytes(progress.bytes_per_sec) + "/s");
		}
		if (job && (job.status === "running" || job.status === "queued")) {
			parts.push(progressPercent(job).toFixed(0) + "%");
		}
		return parts;
	}

	function progressHTML(job) {
		if (!job) {
			return "";
		}
		var percent = progressPercent(job);
		return '' +
			'<div class="progress-card" data-progress-job="' + attr(job.id) + '">' +
				'<div class="progress-head">' +
					'<span class="progress-stage">' + escapeHTML(job.stage || job.status) + "</span>" +
					'<span class="progress-message" data-job-message="' + attr(job.id) + '">' + escapeHTML(job.message || "") + "</span>" +
				"</div>" +
				'<div class="progress-track"><div class="progress-fill" data-job-fill="' + attr(job.id) + '" style="width:' + percent.toFixed(1) + '%"></div></div>' +
				'<div class="progress-meta"><span>' + escapeHTML(progressParts(job, false).join(" · ")) + '</span><span data-job-status="' + attr(job.id) + '">' + statusBadge(job.status) + "</span></div>" +
			"</div>";
	}

	function progressText(job) {
		return progressParts(job, true).join(" · ");
	}

	function renderTransfers() {
		var dock = $("#transfer-dock");
		if (!dock) {
			return;
		}
		var jobs = sortedJobs().filter(function (job) {
			return (job.kind === "install" || job.kind === "mod" || job.kind === "mod-update") && (job.status === "running" || job.status === "queued");
		});
		dock.hidden = !jobs.length;
		document.body.classList.toggle("has-transfers", jobs.length > 0);
		if (!jobs.length) {
			dock.replaceChildren();
			return;
		}
		dock.innerHTML = '<p class="transfer-dock-title">' + escapeHTML(t("Downloads")) + "</p>" + jobs.map(function (job) {
			var percent = progressPercent(job);
			return '<a class="transfer" href="#/jobs/' + attr(job.id) + '">' +
				'<div class="transfer-head"><span class="transfer-name">' + escapeHTML(t(jobLabel(job.kind))) + " · " + escapeHTML(job.target || "") + "</span>" +
					'<span class="transfer-percent">' + percent.toFixed(0) + "%</span></div>" +
				'<p class="transfer-stage">' + escapeHTML(job.message || job.stage || job.status) + "</p>" +
				'<div class="transfer-track"><div class="transfer-fill" style="width:' + percent.toFixed(1) + '%"></div></div>' +
				'<span class="transfer-meta">' + escapeHTML(progressText(job)) + "</span>" +
			"</a>";
		}).join("");
		i18n.apply(dock);
	}

	function loaderName(loader) {
		if (loader === "neoforge") {
			return "NeoForge";
		}
		return loader.charAt(0).toUpperCase() + loader.slice(1);
	}

	function loaderLabel(instance) {
		var loader = instance.loader || "vanilla";
		if (loader === "vanilla") {
			return "Vanilla";
		}
		return loaderName(loader) + (instance.loader_version ? " " + instance.loader_version : "");
	}

	function loaderTypeLabel(loader) {
		return loader === "vanilla" ? "Vanilla" : loaderName(loader);
	}

	function mirrorLabel(value) {
		var match = MIRRORS.find(function (item) { return item.value === value; });
		return match ? match.label : MIRRORS[0].label;
	}

	var PICKER_CHEVRON = '<svg class="picker-caret" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>';

	function pickerField(id, value, label, disabled) {
		return '<div class="picker-field-wrap">' +
			'<input type="hidden" id="field-' + id + '" name="' + id + '" value="' + attr(value) + '">' +
			'<button class="picker-field" type="button" id="field-' + id + '-button" data-picker-field="' + id + '"' + (disabled ? " disabled" : "") + (disabled ? ' data-locked="1"' : "") + '>' +
				'<span class="picker-value">' + escapeHTML(label) + "</span>" + PICKER_CHEVRON +
			"</button></div>";
	}

	function setPickerValue(id, value, label, disabled) {
		var input = $("#field-" + id);
		var button = $("#field-" + id + "-button");
		if (input) {
			input.value = value;
		}
		if (button) {
			var labelElement = button.querySelector(".picker-value");
			if (labelElement) {
				labelElement.textContent = label;
			}
			button.disabled = Boolean(disabled);
			button.dataset.locked = disabled ? "1" : "";
			i18n.apply(button);
		}
		if (id === "java_path") {
			updateJavaRows(value);
		}
		if (id === "version" || id === "loader" || id === "loader_version") {
			updateSuggestedName();
		}
	}

	function openPicker(config) {
		state.picker = Object.assign({ query: "", options: [], searchable: true }, config);
		$("#picker-search").value = "";
		$("#picker-search-wrap").hidden = config.searchable === false;
		$("#picker-custom-input").value = "";
		$("#picker-custom-input").placeholder = config.customPlaceholder || "Custom value";
		$("#picker-custom").hidden = !config.allowCustom;
		$("#picker-backdrop").hidden = false;
		renderPicker();
		window.setTimeout(function () {
			var target;
			if (config.searchable === false) {
				target = config.allowCustom ? $("#picker-custom-input") : $("#picker-list .picker-option");
			} else {
				target = $("#picker-search");
			}
			if (target) {
				target.focus();
			}
		}, 0);
	}

	function closePicker() {
		state.picker = null;
		$("#picker-backdrop").hidden = true;
		$("#picker-list").innerHTML = "";
	}

	function renderPicker() {
		if (!state.picker) {
			return;
		}
		$("#picker-title").textContent = t(state.picker.title, state.picker.titleVars);
		$("#picker-search").placeholder = t(state.picker.search || "Search");
		$("#picker-custom-input").placeholder = t(state.picker.customPlaceholder || "Custom value");
		var options = filterItems(state.picker.options, state.picker.query, ["label", "type", "date", "meta"]);
		var selected = state.picker.selected;
		$("#picker-list").replaceChildren(tHTML(options.map(function (item) {
			var meta = "";
			if (item.type) {
				meta = item.date || "";
			} else if (item.meta) {
				meta = t(item.meta);
			}
			var badge = "";
			if (item.type) {
				var badgeClass = item.type === "release" ? "badge-success" : (item.type === "snapshot" ? "badge-warning" : "badge-muted");
				badge = '<span class="badge ' + badgeClass + '">' + escapeHTML(t(item.type)) + "</span>";
			} else if (item.stable !== undefined) {
				badge = '<span class="badge ' + (item.stable ? "badge-success" : "badge-warning") + '">' + escapeHTML(t(item.stable ? "Stable" : "Unstable")) + "</span>";
			}
			return '<button class="picker-option' + (item.value === selected ? " selected" : "") + '" type="button" role="option" aria-selected="' + (item.value === selected ? "true" : "false") + '" data-picker-option="' + attr(item.value) + '">' +
				'<span class="picker-option-main"><strong>' + escapeHTML(item.label) + "</strong>" + (meta ? "<small>" + escapeHTML(meta) + "</small>" : "") + "</span>" + badge +
			"</button>";
		}).join("")));
		$("#picker-empty").hidden = options.length > 0;
		$("#picker-empty").textContent = t("No results");
	}

	function jobTable(jobs) {
		if (!jobs.length) {
			return '<div class="empty"><h2>No activity yet</h2><p>Installs, launches and sign-ins will appear here.</p></div>';
		}
		var rows = jobs.map(function (job) {
			return "<tr>" +
				"<td>" + statusBadge(job.status) + "</td>" +
				'<td><a class="mono" href="#/jobs/' + attr(job.id) + '">' + escapeHTML(jobLabel(job.kind)) + "</a></td>" +
				"<td>" + escapeHTML(job.target || "—") + "</td>" +
				'<td class="muted nowrap">' + escapeHTML(formatTime(job.started_at)) + "</td>" +
				'<td class="mono muted">' + escapeHTML(progressText(job)) + "</td>" +
				"</tr>";
		}).join("");
		return '<div class="table-wrap"><table class="data"><thead><tr><th>Status</th><th>Task</th><th>Target</th><th>Started</th><th>Progress</th></tr></thead><tbody>' + rows + "</tbody></table></div>";
	}

	/* ---------------------------------------------------------------------
	 * routing
	 * ------------------------------------------------------------------- */

	function parseRoute() {
		var raw = window.location.hash.replace(/^#\/?/, "");
		var parts = raw.split("/").filter(Boolean).map(function (part) {
			try {
				return decodeURIComponent(part);
			} catch (error) {
				return part;
			}
		});
		if (parts.length === 0) {
			return { name: "overview" };
		}
		switch (parts[0]) {
			case "instances":
				if (parts[1] && parts[2] === "edit") {
					return { name: "edit", id: parts[1] };
				}
				if (parts[1] && parts[2] === "mods") {
					return { name: "mods", id: parts[1] };
				}
				if (parts[1]) {
					return { name: "instance", id: parts[1] };
				}
				return { name: "instances" };
			case "versions":
				return { name: "versions" };
			case "accounts":
				return { name: "accounts" };
			case "settings":
				return { name: "settings" };
			case "tasks":
				return { name: "tasks" };
			case "jobs":
				if (parts[1]) {
					return { name: "job", id: parts[1] };
				}
				return { name: "tasks" };
			default:
				return { name: "overview" };
		}
	}

	function navigate(path) {
		var target = "#" + path;
		if (window.location.hash === target) {
			route();
			return;
		}
		window.location.hash = target;
	}

	function route() {
		state.active = parseRoute();
		var key = routeKey();
		if (key !== state.lastRoute) {
			state.lastRoute = key;
			window.scrollTo(0, 0);
		}
		setNav();
		render();
	}

	function routeKey() {
		return state.active.name + (state.active.id ? ":" + state.active.id : "");
	}

	function updateLangButton() {
		var value = $("#lang-value");
		if (value) {
			value.textContent = i18n.lang === "zh-CN" ? "中文" : "EN";
		}
	}

	function setNav() {
		var name = state.active.name;
		var topActive = {
			overview: "overview",
			tasks: "tasks",
			job: "tasks"
		}[name] || "";
		var sideActive = {
			overview: "overview",
			instances: "instances",
			instance: "instances",
			edit: "instances",
			mods: "instances",
			versions: "versions",
			accounts: "accounts",
			settings: "settings"
		}[name] || "";
		$$("[data-nav]").forEach(function (link) {
			var active = link.classList.contains("nav-link") ? topActive : sideActive;
			link.classList.toggle("active", link.dataset.nav === active);
		});
		document.title = t(pageTitle(name)) + " · " + t("Acovia MC Launcher");
	}

	function pageTitle(name) {
		switch (name) {
			case "instances": return "Instances";
			case "instance": return "Instance";
			case "edit": return "General";
			case "mods": return "Mods";
			case "versions": return "Versions";
			case "accounts": return "Accounts";
			case "settings": return "Settings";
			case "tasks": return "Tasks";
			case "job": return "Task";
			default: return "Overview";
		}
	}

	/* ---------------------------------------------------------------------
	 * rendering
	 * ------------------------------------------------------------------- */

	function render() {
		if (!state.data) {
			return;
		}
		var view = $("#view");
		var html = "";
		switch (state.active.name) {
			case "instances":
				html = viewInstances();
				break;
			case "instance":
				html = viewInstance(state.active.id);
				break;
			case "edit":
				html = viewEdit(state.active.id);
				break;
			case "mods":
				html = viewInstanceMods(state.active.id);
				break;
			case "versions":
				html = viewVersions();
				break;
			case "accounts":
				html = viewAccounts();
				break;
			case "settings":
				html = viewSettings();
				break;
			case "tasks":
				html = viewTasks();
				break;
			case "job":
				html = viewJob(state.active.id);
				break;
			default:
				html = viewOverview();
		}
		if (state.active.name === "mods" && state.modSelectionInstance !== state.active.id) {
			state.modSelected.clear();
			state.modSelectionInstance = state.active.id;
		} else if (state.active.name !== "mods") {
			state.modSelected.clear();
		}
		view.replaceChildren(tHTML(html));
		applySidebarMode();
		updateSidebarActive();
		afterRender();
		renderTransfers();
	}

	function applySidebarMode() {
		if (!state.data) {
			return;
		}
		var editMode = state.active.name === "edit" || state.active.name === "mods";
		$("#sidebar-default").hidden = editMode;
		$("#sidebar-edit").hidden = !editMode;
		if (editMode) {
			var instance = instanceById(state.active.id);
			$("#sidebar-edit").replaceChildren(tHTML(editSidebarHTML(instance, state.active.name)));
		}
	}

	function renderSidebar() {
		if (!state.data) {
			return;
		}
		if (state.active.name === "edit" || state.active.name === "mods") {
			applySidebarMode();
			return;
		}
		$("#sidebar-datadir").textContent = state.data.data_dir;
		$("#sidebar-version").textContent = "amcl " + state.data.version;
		var container = $("#sidebar-instances");
		if (!state.data.instances.length) {
			container.replaceChildren(tHTML('<li><span class="sidebar-muted">No instances yet</span></li>'));
			return;
		}
		var activeID = state.active.name === "instance" ? state.active.id : "";
		container.replaceChildren(tHTML(state.data.instances.map(function (instance) {
			var active = instance.id === activeID ? " active" : "";
			return '<li><a class="sidebar-link' + active + '" data-instance-id="' + attr(instance.id) + '" href="#/instances/' + encodeURIComponent(instance.id) + '">' +
				'<span class="instance-dot' + (isRunning(instance) ? " running" : "") + '"></span>' +
				"<span>" + escapeHTML(instance.name) + "</span>" +
				"</a></li>";
		}).join("")));
	}

	function editSidebarHTML(instance, page) {
		if (!instance) {
			return "";
		}
		function link(label, target, active) {
			return '<li><a class="sidebar-link' + (active ? " active" : "") + '" href="#/instances/' + encodeURIComponent(instance.id) + "/" + target + '"><span>' + escapeHTML(label) + "</span></a></li>";
		}
		return '<a class="sidebar-link sidebar-back" href="#/instances/' + encodeURIComponent(instance.id) + '"><span>←</span><span>Back to instance</span></a>' +
			'<p class="sidebar-heading">Instance settings</p><ul class="sidebar-list">' +
			link("General", "edit", page === "edit") +
			link("Mods", "mods", page === "mods") +
			'</ul><button class="sidebar-link sidebar-open" type="button" data-action="open-instance-dir" data-id="' + attr(instance.id) + '"><span>Open folder</span><span class="sidebar-arrow">' + ICONS.external + "</span></button>";
	}

	function updateSidebarActive() {
		var activeID = state.active.name === "instance" ? state.active.id : "";
		$$("#sidebar-instances .sidebar-link").forEach(function (link) {
			link.classList.toggle("active", link.dataset.instanceId === activeID);
		});
	}

	function afterRender() {
		if (state.active.name === "instance") {
			var instance = instanceById(state.active.id);
			var job = instance ? latestJobFor(instance.id) : null;
			if (job) {
				hydrateConsole(job.id);
			}
		}
		if (state.active.name === "edit") {
			var loader = $("#field-loader");
			var version = $("#field-version");
			var loaderVersion = $("#field-loader_version");
			if (loader && version) {
				populateLoaderOptions(loader.value, version.value.trim(), loaderVersion ? loaderVersion.value : "");
			}
		}
		if (state.active.name === "mods") {
			var modInstance = instanceById(state.active.id);
			if (modInstance) {
				if (!state.installedMods.has(modInstance.id)) {
					loadInstalledMods(modInstance.id);
				}
				if (!state.modUpdates.has(modInstance.id)) {
					loadModUpdates(modInstance.id, false);
				}
			}
		}
		if (state.active.name === "job") {
			hydrateConsole(state.active.id);
		}
	}

	function viewOverview() {
		var instances = state.data.instances;
		var ready = instances.filter(isInstalled).length;
		var running = instances.filter(isRunning).length;
		var jobs = sortedJobs().slice(0, 5);
		var quick = instances.slice(0, 4);

		return '' +
			'<header class="page-head">' +
				"<div>" +
					'<p class="eyebrow">ACOVIA MINECRAFT LAUNCHER</p>' +
					"<h1>Overview</h1>" +
					'<p class="lead">Keep instances ready, install versions and launch Minecraft Java Edition from one local console.</p>' +
				"</div>" +
				'<div class="head-actions">' +
					'<button class="btn btn-primary" type="button" data-action="new-instance">' + ICONS.plus + "New instance</button>" +
				"</div>" +
			"</header>" +
			'<section class="stat-grid">' +
				statCard("Instances", instances.length, t("{n} ready to play", { n: ready })) +
				statCard("Running", running, running ? "game processes" : "nothing running") +
				statCard("Java", state.data.javas.length, state.data.javas.length ? t("{n} installations detected", { n: state.data.javas.length }) : "set a Java path") +
				statCard("Accounts", state.data.accounts.length, accountsNote()) +
			"</section>" +
			'<section class="section">' +
				'<div class="section-head"><h2>Quick launch</h2><a href="#/instances">All instances →</a></div>' +
				(quick.length ? '<div class="instance-grid">' + quick.map(instanceCard).join("") + "</div>" : emptyInstances()) +
			"</section>" +
			'<section class="section">' +
				'<div class="section-head"><h2>Recent activity</h2>' + (jobs.length ? '<a href="#/jobs/' + attr(jobs[0].id) + '">Latest job →</a>' : "") + "</div>" +
				jobTable(jobs) +
			"</section>";
	}

	function viewTasks() {
		var jobs = sortedJobs();
		var active = jobs.filter(function (job) {
			return job.status === "running" || job.status === "queued";
		});
		var recent = jobs.filter(function (job) {
			return job.status !== "running" && job.status !== "queued";
		}).slice(0, 20);
		var activeHTML = active.length
			? '<div class="task-list">' + active.map(function (job) {
				return '<a class="task-row" href="#/jobs/' + attr(job.id) + '">' + progressHTML(job) + "</a>";
			}).join("") + "</div>"
			: '<div class="empty"><h2>' + escapeHTML(t("No tasks are running.")) + '</h2><p>' + escapeHTML(t("Installs, downloads and sign-ins appear here while they are running.")) + "</p></div>";
		return '' +
			'<header class="page-head"><div><p class="eyebrow">' + escapeHTML(t("Activity")) + '</p><h1>' + escapeHTML(t("Tasks")) + '</h1>' +
				'<p class="lead">' + escapeHTML(t("Running and recent installs, downloads and sign-ins.")) + "</p></div></header>" +
			'<section class="section"><div class="section-head"><h2>' + escapeHTML(t("Ongoing")) + '</h2><span class="muted mono">' + escapeHTML(t("{n} active", { n: active.length })) + "</span></div>" + activeHTML + "</section>" +
			'<section class="section"><div class="section-head"><h2>' + escapeHTML(t("Recent")) + '</h2></div>' + jobTable(recent) + "</section>";
	}

	function accountsNote() {
		if (!state.data.accounts.length) {
			return "add an offline account";
		}
		var selected = state.data.accounts.find(function (account) { return account.default; });
		return selected ? "default: " + selected.name : "no default account";
	}

	function statCard(label, value, note) {
		return '<div class="stat-card"><p class="stat-label">' + escapeHTML(label) + '</p><p class="stat-value">' + escapeHTML(value) + '</p><p class="stat-note">' + escapeHTML(note) + "</p></div>";
	}

	function emptyInstances() {
		return '<div class="empty"><h2>No instances yet</h2><p>Create an instance, pick a Minecraft version and install it. The launcher downloads the client, libraries and assets for you.</p><div class="btn-line"><button class="btn btn-primary" type="button" data-action="new-instance">' + ICONS.plus + "Create instance</button></div></div>";
	}

	function instanceCard(instance) {
		return '<article class="instance-card">' +
			'<div class="instance-card-head">' +
				'<div class="instance-icon">' + escapeHTML(initial(instance.name)) + "</div>" +
				'<div class="instance-title"><h3><a href="#/instances/' + encodeURIComponent(instance.id) + '" style="color:inherit;text-decoration:none">' + escapeHTML(instance.name) + "</a></h3><p>" + escapeHTML(instance.version) + " · " + escapeHTML(t(loaderLabel(instance))) + "</p></div>" +
			"</div>" +
			'<div class="instance-card-meta">' + runningBadge(instance) +
				'<span class="badge badge-muted">' + instance.memory_mb + " MiB</span>" +
				(instance.server ? '<span class="badge badge-muted">' + escapeHTML(instance.server) + "</span>" : "") +
			"</div>" +
			'<div class="instance-card-actions">' + runButton(instance, true) + consoleLink(instance, true) + "</div>" +
		"</article>";
	}

	function runButton(instance, small) {
		var size = small ? " btn-sm" : "";
		if (isRunning(instance)) {
			return '<button class="btn btn-danger' + size + '" type="button" data-action="stop" data-id="' + attr(instance.id) + '">' + ICONS.stop + "Stop</button>";
		}
		return '<button class="btn btn-primary' + size + '" type="button" data-action="launch" data-id="' + attr(instance.id) + '">' + ICONS.play + "Launch</button>";
	}

	function consoleLink(instance, small) {
		return '<a class="btn' + (small ? " btn-sm" : "") + '" href="#/instances/' + encodeURIComponent(instance.id) + '">' + ICONS.console + "Console</a>";
	}

	function viewInstances() {
		var instances = state.data.instances;
		var body = "";
		if (instances.length) {
			body = '<div class="instance-list">' + instances.map(function (instance) {
				return '<div class="instance-row">' +
					'<div class="instance-row-main">' +
						'<div class="instance-icon">' + escapeHTML(initial(instance.name)) + "</div>" +
						'<div class="instance-row-info">' +
							"<h3><a href=\"#/instances/" + encodeURIComponent(instance.id) + "\">" + escapeHTML(instance.name) + "</a></h3>" +
							"<p>" + escapeHTML(instance.version) + " · " + escapeHTML(t(loaderLabel(instance))) + " · " + instance.memory_mb + " MiB</p>" +
						"</div>" +
					"</div>" +
					'<div class="instance-row-actions">' + runningBadge(instance) + runButton(instance, true) + consoleLink(instance, true) +
						'<button class="btn btn-sm" type="button" data-action="edit-instance" data-id="' + attr(instance.id) + '">' + ICONS.edit + "Edit</button>" +
						'<button class="btn btn-ghost btn-sm" type="button" data-action="delete-instance" data-id="' + attr(instance.id) + '">' + ICONS.trash + "Delete</button>" +
					"</div>" +
				"</div>";
			}).join("") + "</div>";
		} else {
			body = emptyInstances();
		}
		return '' +
			'<header class="page-head">' +
				"<div><p class=\"eyebrow\">Library</p><h1>Instances</h1><p class=\"lead\">Each instance has its own game directory, account, Java runtime and memory settings.</p></div>" +
				'<div class="head-actions"><button class="btn btn-primary" type="button" data-action="new-instance">' + ICONS.plus + "New instance</button></div>" +
			"</header>" + body;
	}

	function viewInstance(id) {
		var instance = instanceById(id);
		if (!instance) {
			return notFound("Instance not found", "This instance does not exist or has been deleted.", "#/instances", "Back to instances");
		}
		var job = latestJobFor(instance.id);
		var actions = runButton(instance, false);
		actions += '<button class="btn" type="button" data-action="edit-instance" data-id="' + attr(instance.id) + '">' + ICONS.edit + "Edit</button>";
		actions += '<button class="btn btn-ghost" type="button" data-action="delete-instance" data-id="' + attr(instance.id) + '">' + ICONS.trash + "Delete</button>";

		var account = accountById(instance.account_id);
		var accountLabel = account ? account.name : (state.data.default_account ? "default account" : "not set");
		var javaLabel = instance.java_path || "auto-detect";
		var jobID = job ? job.id : "";

		return '' +
			'<p class="breadcrumb"><a href="#/instances">Instances</a><span>/</span><span>' + escapeHTML(instance.name) + "</span></p>" +
			'<div class="detail-head">' +
				'<div class="detail-title"><div class="instance-icon">' + escapeHTML(initial(instance.name)) + "</div>" +
					"<div><h1>" + escapeHTML(instance.name) + "</h1>" +
						'<div class="detail-sub">' + runningBadge(instance) +
							'<span class="badge badge-accent">' + escapeHTML(instance.version) + "</span>" +
							'<span class="badge">' + escapeHTML(loaderLabel(instance)) + "</span>" +
							'<span class="badge badge-muted">' + instance.memory_mb + " MiB</span>" +
						"</div>" +
					"</div>" +
				"</div>" +
				'<div class="head-actions">' + actions + "</div>" +
			"</div>" +
			(job && (job.status === "running" || job.status === "queued") ? progressHTML(job) : "") +
			'<dl class="detail-grid">' +
				detailCell("Minecraft", instance.version) +
				detailCell("Loader", t(loaderLabel(instance))) +
				detailCell("Account", accountLabel) +
				detailCell("Java", javaLabel) +
				detailCell("Memory", instance.memory_mb + " MiB (" + t("min") + " " + instance.min_memory_mb + " MiB)") +
			"</dl>" +
			'<p class="detail-path"><span>Game directory</span><code>' + escapeHTML(instance.game_dir) + "</code></p>" +
			consoleHTML(job, true);
	}

	function modSearchHTML(instance) {
		var provider = state.modProvider;
		return '<div data-mods="' + attr(instance.id) + '">' +
			'<div class="mod-search">' +
				'<button class="picker-field mod-provider-button" type="button" data-action="pick-mod-provider" data-id="' + attr(instance.id) + '">' +
					'<span class="picker-value">' + escapeHTML(providerLabel(provider)) + "</span>" + PICKER_CHEVRON +
				"</button>" +
				'<input id="mod-search" type="search" placeholder="Search mods" value="' + attr(state.modInstance === instance.id ? state.modQuery : "") + '">' +
				'<button class="btn btn-primary" type="button" data-action="search-mods" data-id="' + attr(instance.id) + '">Search</button>' +
			"</div>" +
			'<div id="mod-results">' + modResultsHTML() + "</div>" +
		"</div>";
	}

	function openModsModal(instanceID) {
		var instance = instanceById(instanceID);
		if (!instance) {
			return;
		}
		if (instance.loader === "vanilla") {
			toast(t("Vanilla instances cannot load mods. Use Fabric, Quilt, Forge or NeoForge."), "warning");
			return;
		}
		if (state.modInstance !== instanceID) {
			state.modInstance = instanceID;
			state.modQuery = "";
			state.modResults = null;
			state.modError = "";
			state.modLoading = false;
		}
		openModal("Mods", modSearchHTML(instance));
		searchMods(instanceID, 0);
	}

	function modSelectionKey(instanceID, filename) {
		return instanceID + "\n" + filename;
	}

	function selectedModFiles(instanceID) {
		var mods = state.installedMods.get(instanceID) || [];
		return mods.filter(function (mod) {
			return state.modSelected.has(modSelectionKey(instanceID, mod.filename));
		}).map(function (mod) {
			return mod.filename;
		});
	}

	function installedModsHTML(instanceID) {
		var mods = state.installedMods.get(instanceID);
		if (!mods) {
			return '<p class="muted">Loading installed mods…</p>';
		}
		if (!mods.length) {
			return '<p class="muted">No mods installed.</p>';
		}
		var selected = selectedModFiles(instanceID).length;
		var all = selected > 0 && selected === mods.length;
		var updateEntry = state.modUpdates.get(instanceID);
		var updateCount = updateEntry ? updateEntry.updates.length : 0;
		var checking = Boolean(updateEntry && updateEntry.loading);
		var toolbar = '<div class="mod-toolbar">' +
			'<label class="check mod-select-all"><input type="checkbox" data-mod-select-all data-id="' + attr(instanceID) + '"' + (all ? " checked" : "") + '><span>' + escapeHTML(t("Select all")) + "</span></label>" +
			'<span class="muted mono" data-mod-selected-count>' + (selected ? escapeHTML(t("{n} selected", { n: selected })) : "") + "</span>" +
			'<div class="mod-bulk" data-mod-bulk' + (selected ? "" : " hidden") + '>' +
				'<button class="btn btn-sm" type="button" data-action="bulk-mod" data-op="enable">' + escapeHTML(t("Enable")) + "</button>" +
				'<button class="btn btn-sm" type="button" data-action="bulk-mod" data-op="disable">' + escapeHTML(t("Disable")) + "</button>" +
				'<button class="btn btn-sm btn-danger" type="button" data-action="bulk-mod" data-op="delete">' + escapeHTML(t("Delete")) + "</button>" +
			"</div>" +
			'<div class="mod-toolbar-actions"><button class="btn btn-sm" type="button" data-action="check-mod-updates" data-id="' + attr(instanceID) + '"' + (checking ? " disabled" : "") + ">" + escapeHTML(t(checking ? "Checking…" : "Check updates")) + (updateCount ? ' <span class="badge badge-accent">' + updateCount + "</span>" : "") + "</button></div>" +
		"</div>";
		return toolbar + '<div class="mod-installed-list">' + mods.map(function (mod) {
			var name = mod.filename.replace(/\.disabled$/i, "");
			var label = mod.name || name;
			var checked = state.modSelected.has(modSelectionKey(instanceID, mod.filename));
			var modUpdate = updateEntry && updateEntry.updates.find(function (update) {
				return update.filename === mod.filename;
			});
			return '<div class="mod-installed-row" data-mod-row data-filename="' + attr(mod.filename) + '">' +
				'<label class="mod-check"><input type="checkbox" data-mod-select data-id="' + attr(instanceID) + '" data-filename="' + attr(mod.filename) + '"' + (checked ? " checked" : "") + ' aria-label="' + escapeHTML(t("Select {name}", { name: name })) + '"></label>' +
				'<div class="mod-installed-name"><code title="' + attr(name) + '">' + escapeHTML(label) + "</code>" +
					'<span class="badge ' + (mod.enabled ? "badge-success" : "") + '">' + escapeHTML(t(mod.enabled ? "Enabled" : "Disabled")) + "</span>" +
					(modUpdate ? '<span class="badge badge-warning">' + escapeHTML(t("Update")) + "</span>" : "") +
				"</div>" +
				'<div class="mod-installed-actions"><span>' + formatBytes(mod.size) + "</span>" +
					'<button class="icon-btn mod-menu" type="button" data-action="mod-menu" data-id="' + attr(instanceID) + '" data-filename="' + attr(mod.filename) + '" data-enabled="' + (mod.enabled ? "1" : "0") + '" aria-label="' + escapeHTML(t("Mod actions")) + '" title="' + escapeHTML(t("Mod actions")) + '">' + ICONS.more + "</button>" +
				"</div>" +
			"</div>";
		}).join("") + "</div>";
	}

	function updateModToolbar(instanceID) {
		var mods = state.installedMods.get(instanceID) || [];
		var selected = selectedModFiles(instanceID).length;
		var selectAll = $("[data-mod-select-all]");
		if (selectAll) {
			selectAll.checked = mods.length > 0 && selected === mods.length;
			selectAll.indeterminate = selected > 0 && selected < mods.length;
		}
		var count = $("[data-mod-selected-count]");
		if (count) {
			count.textContent = selected ? t("{n} selected", { n: selected }) : "";
		}
		var bulk = $("[data-mod-bulk]");
		if (bulk) {
			bulk.hidden = selected === 0;
		}
	}

	function installedModsCount(instanceID) {
		var mods = state.installedMods.get(instanceID);
		if (!mods) {
			return t("Loading installed mods…");
		}
		return t("{n} installed", { n: mods.length });
	}

	function modResultsHTML() {
		if (state.modLoading) {
			return '<p class="muted">Searching…</p>';
		}
		if (state.modError) {
			return '<p class="form-error">' + escapeHTML(state.modError) + "</p>";
		}
		if (state.modResults === null) {
			return '<p class="muted">Search Modrinth or CurseForge for mods compatible with this instance.</p>';
		}
		if (!state.modResults.length) {
			return '<p class="muted">No results.</p>';
		}
		var limit = state.modLimit || 20;
		var total = state.modTotal || state.modResults.length;
		var page = Math.floor(state.modOffset / limit) + 1;
		var pages = Math.max(1, Math.ceil(total / limit));
		var previous = Math.max(0, state.modOffset - limit);
		var next = state.modOffset + limit;
		var pagination = '<div class="mod-pagination">' +
			'<button class="btn btn-sm" type="button" data-action="mod-page" data-offset="' + previous + '"' + (page <= 1 ? " disabled" : "") + ">Previous</button>" +
			'<span class="muted mono">' + escapeHTML(t("Page {page} / {pages}", { page: page, pages: pages })) + " · " + escapeHTML(t("{n} results", { n: total })) + "</span>" +
			'<button class="btn btn-sm" type="button" data-action="mod-page" data-offset="' + next + '"' + (page >= pages ? " disabled" : "") + ">Next</button>" +
		"</div>";
		return '<div class="mod-list">' + state.modResults.map(function (mod) {
			return '<article class="mod-card">' +
				'<div class="mod-card-main"><h3>' + escapeHTML(mod.name) + '</h3><p>' + escapeHTML(mod.description) + "</p>" +
					'<small>' + escapeHTML(mod.author || "—") + " · " + escapeHTML(formatCount(mod.downloads)) + "</small>" +
				"</div>" +
				'<button class="btn btn-primary btn-sm" type="button" data-action="install-mod" data-id="' + attr(mod.id) + '" data-provider="' + attr(mod.provider) + '">Install</button>' +
			"</article>";
		}).join("") + "</div>" + pagination;
	}

	function updateModsPanel(instanceID) {
		var results = $("#mod-results");
		if (results) {
			results.replaceChildren(tHTML(modResultsHTML()));
		}
		var installed = $("#mod-installed");
		if (installed) {
			installed.replaceChildren(tHTML(installedModsHTML(instanceID)));
		}
		var count = $("#mod-installed-count");
		if (count) {
			count.textContent = installedModsCount(instanceID);
		}
		updateModToolbar(instanceID);
		$$("[data-action='pick-mod-provider'] .picker-value").forEach(function (label) {
			label.textContent = t(providerLabel(state.modProvider));
		});
	}

	function searchMods(instanceID, offset) {
		var input = $("#mod-search");
		var provider = state.modProvider || "modrinth";
		offset = typeof offset === "number" && offset >= 0 ? offset : 0;
		state.modInstance = instanceID;
		state.modQuery = input ? input.value : state.modQuery;
		state.modOffset = offset;
		state.modResults = null;
		state.modError = "";
		state.modLoading = true;
		updateModsPanel(instanceID);
		var url = "/api/mods/search?instance_id=" + encodeURIComponent(instanceID) +
			"&provider=" + encodeURIComponent(provider) +
			"&offset=" + offset +
			"&limit=" + state.modLimit +
			"&q=" + encodeURIComponent(state.modQuery);
		api(url).then(function (data) {
			if (state.modInstance === instanceID && state.modProvider === provider) {
				state.modResults = data.projects || [];
				state.modTotal = data.total || state.modResults.length;
				state.modOffset = data.offset || offset;
				state.modLimit = data.limit || state.modLimit;
			}
		}).catch(function (error) {
			if (state.modInstance === instanceID && state.modProvider === provider) {
				state.modResults = null;
				state.modError = error.message;
			}
		}).finally(function () {
			state.modLoading = false;
			if (state.modInstance === instanceID) {
				updateModsPanel(instanceID);
			}
		});
	}

	function loadInstalledMods(instanceID, force) {
		if (!force && state.installedMods.has(instanceID)) {
			return;
		}
		api("/api/instances/" + encodeURIComponent(instanceID) + "/mods").then(function (data) {
			state.installedMods.set(instanceID, data.mods || []);
		}).catch(function () {
			state.installedMods.set(instanceID, []);
		}).finally(function () {
			if (state.active.name === "mods" && state.active.id === instanceID && $("#mod-installed")) {
				updateModsPanel(instanceID);
			}
		});
	}

	function loadModUpdates(instanceID, force) {
		var entry = state.modUpdates.get(instanceID);
		if (!force && entry) {
			return Promise.resolve(entry.updates || []);
		}
		if (entry && entry.loading && entry.promise) {
			return entry.promise;
		}
		var promise = api("/api/instances/" + encodeURIComponent(instanceID) + "/mods/updates").then(function (data) {
			var updates = data.updates || [];
			state.modUpdates.set(instanceID, { loading: false, updates: updates, error: "" });
			return updates;
		}).catch(function (error) {
			state.modUpdates.set(instanceID, {
				loading: false,
				updates: entry ? entry.updates : [],
				error: error.message
			});
			return [];
		}).finally(function () {
			if (state.active.name === "mods" && state.active.id === instanceID && $("#mod-installed")) {
				updateModsPanel(instanceID);
			}
		});
		state.modUpdates.set(instanceID, {
			loading: true,
			updates: entry ? entry.updates : [],
			error: "",
			promise: promise
		});
		if (state.active.name === "mods" && state.active.id === instanceID) {
			updateModsPanel(instanceID);
		}
		return promise;
	}

	function formatCount(value) {
		value = Number(value) || 0;
		if (value >= 1000000) {
			return (value / 1000000).toFixed(1) + "M";
		}
		if (value >= 1000) {
			return (value / 1000).toFixed(1) + "k";
		}
		return String(value);
	}

	function detailCell(label, value, mono) {
		return '<div class="detail-cell"><dt>' + escapeHTML(label) + '</dt><dd' + (mono ? ' class="mono"' : "") + ' title="' + attr(value) + '">' + escapeHTML(value || "—") + "</dd></div>";
	}

	function viewVersions() {
		if (state.versions === null) {
			if (state.versionsError) {
				return '' +
					'<header class="page-head"><div><p class="eyebrow">Mojang manifest</p><h1>Versions</h1></div></header>' +
					'<div class="empty"><h2>Could not load versions</h2><p>' + escapeHTML(state.versionsError) + '</p><div class="btn-line"><button class="btn btn-primary" type="button" data-action="refresh-versions">' + ICONS.refresh + "Try again</button></div></div>";
			}
			if (!state.versionsLoading) {
				loadVersions(state.versionsAll).then(function () {
					if (state.active.name === "versions") {
						render();
					}
				}).catch(function () {
					if (state.active.name === "versions") {
						render();
					}
				});
			}
			return '<header class="page-head"><div><p class="eyebrow">Mojang manifest</p><h1>Versions</h1><p class="lead">Loading the version manifest…</p></div></header>';
		}

		var versions = filterItems(state.versions, state.versionQuery, ["id", "type"]);
		var rows = versionRowsHTML(versions.slice(0, 500));

		return '' +
			'<header class="page-head">' +
				"<div><p class=\"eyebrow\">Mojang manifest</p><h1>Versions</h1><p class=\"lead\">Choose a release or snapshot and turn it into an instance with the loader of your choice.</p></div>" +
				'<div class="head-actions"><button class="btn" type="button" data-action="refresh-versions">' + ICONS.refresh + "Refresh</button></div>" +
			"</header>" +
			'<div class="row mb-16" style="justify-content:space-between">' +
				'<div class="row"><input id="version-search" type="search" placeholder="Search versions" value="' + attr(state.versionQuery) + '" style="width:240px">' +
				'<label class="check"><input id="version-all" type="checkbox"' + (state.versionsAll ? " checked" : "") + '><span>Show snapshots and old versions</span></label></div>' +
				'<span class="muted mono" id="version-count">' + versions.length + " versions</span>" +
			"</div>" +
			'<div class="table-wrap"><table class="data"><thead><tr><th>Version</th><th>Type</th><th>Released</th><th></th></tr></thead><tbody id="version-rows">' + rows + "</tbody></table></div>";
	}

	function versionRowsHTML(versions) {
		return versions.map(function (version) {
			return "<tr>" +
				'<td class="mono"><strong>' + escapeHTML(version.id) + "</strong></td>" +
				"<td>" + versionTypeBadge(version.type) + "</td>" +
				'<td class="muted nowrap">' + escapeHTML(formatDate(version.release_time)) + "</td>" +
				'<td class="actions"><button class="btn btn-sm" type="button" data-action="new-instance" data-version="' + attr(version.id) + '">' + ICONS.plus + "New instance</button></td>" +
				"</tr>";
		}).join("");
	}

	function versionTypeBadge(type) {
		var cls = type === "release" ? "badge-success" : (type === "snapshot" ? "badge-warning" : "badge-muted");
		return '<span class="badge ' + cls + '">' + escapeHTML(type || "version") + "</span>";
	}

	function viewAccounts() {
		var accounts = state.data.accounts;
		var body = "";
		if (accounts.length) {
			body = '<div class="account-list">' + accounts.map(function (account) {
				var status = account.expired ? '<span class="badge badge-warning">token expired</span>' : '<span class="badge badge-success">ready</span>';
				var actions = "";
				if (!account.default) {
					actions += '<button class="btn btn-sm" type="button" data-action="account-default" data-id="' + attr(account.id) + '">' + ICONS.check + "Use as default</button>";
				}
				actions += '<button class="btn btn-ghost btn-sm" type="button" data-action="account-delete" data-id="' + attr(account.id) + '">' + ICONS.trash + "Remove</button>";
				return '<div class="account-row">' +
					'<div class="account-avatar">' + escapeHTML(initial(account.name)) + "</div>" +
					'<div class="account-info"><h3>' + escapeHTML(account.name) +
						(account.default ? ' <span class="badge badge-accent">default</span>' : "") + " " + status + "</h3>" +
						"<p>" + escapeHTML(t(account.type)) + " · " + escapeHTML(account.uuid) + "</p></div>" +
					'<div class="account-actions">' + actions + "</div>" +
				"</div>";
			}).join("") + "</div>";
		} else {
			body = '<div class="empty"><h2>No accounts yet</h2><p>Offline accounts work immediately. Microsoft accounts use the device-code flow and can join online-mode servers.</p><div class="btn-line"><button class="btn btn-primary" type="button" data-action="add-offline">Add offline account</button><button class="btn" type="button" data-action="microsoft-login">Sign in with Microsoft</button></div></div>';
		}
		var clientID = state.data.config.auth && state.data.config.auth.microsoft_client_id;
		return '' +
			'<header class="page-head">' +
				"<div><p class=\"eyebrow\">Identity</p><h1>Accounts</h1><p class=\"lead\">The selected account supplies the player name, UUID and access token when the game starts.</p></div>" +
				'<div class="head-actions"><button class="btn" type="button" data-action="add-offline">' + ICONS.plus + "Offline account</button>" +
				'<button class="btn btn-primary" type="button" data-action="microsoft-login">' + ICONS.external + "Microsoft sign-in</button></div>" +
			"</header>" +
			body +
			'<div class="panel mt-16"><div class="panel-head"><h2>Microsoft client id</h2></div>' +
				'<p class="muted" style="margin:0;font-size:13px">' +
				(clientID ? "Configured. Device-code sign-in is ready." : linkedSentence(t("Not configured. Add an Azure public client id in Settings before signing in with Microsoft."), t("Settings"), "#/settings")) +
				"</p></div>";
	}

	function viewSettings() {
		var config = state.data.config;
		var javas = state.data.javas;
		var javaValue = config.java_path || "";
		var javaTable = javas.length
			? '<div class="table-wrap mt-16"><table class="data"><thead><tr><th>Java</th><th>Version</th><th>Vendor</th><th></th></tr></thead><tbody>' + javas.map(function (java) {
				return javaRowHTML(java, javaValue);
			}).join("") + "</tbody></table></div>"
			: '<p class="muted mt-16">No Java installation detected. Install Java 17 or newer, or set a path manually.</p>';

		return '' +
			'<header class="page-head"><div><p class="eyebrow">Launcher</p><h1>Settings</h1><p class="lead">Download sources, Java runtime and the Microsoft application used for device-code sign-in.</p></div></header>' +
			'<form id="settings-form" class="panel">' +
				'<div class="panel-head"><h2>Runtime</h2><p>Saved in config.json</p></div>' +
				'<div class="form-grid">' +
					'<div class="field span-2"><label for="field-java_path-button">Java executable</label>' + pickerField("java_path", javaValue, javaValue || "Auto-detect", false) + '<small>Leave empty to select the lowest compatible Java automatically.</small></div>' +
					'<div class="field"><label for="field-mirror-button">Download source</label>' + pickerField("mirror", config.download.mirror, mirrorLabel(config.download.mirror), false) + '<small>Mirror for the version manifest, libraries and assets.</small></div>' +
					'<div class="field"><label for="settings-concurrency">Download concurrency</label><input id="settings-concurrency" name="concurrency" type="number" min="1" max="128" value="' + attr(config.download.concurrency) + '"></div>' +
					'<div class="field"><label for="settings-retries">Download retries</label><input id="settings-retries" name="retries" type="number" min="0" max="20" value="' + attr(config.download.retries) + '"></div>' +
					'<div class="field"><label for="settings-client-id">Microsoft client id</label><input id="settings-client-id" name="microsoft_client_id" value="' + attr((config.auth && config.auth.microsoft_client_id) || "") + '" placeholder="Azure public client id"><small>Required for Microsoft device-code sign-in.</small></div>' +
					'<div class="field"><label for="settings-curseforge-key">CurseForge API key</label><input id="settings-curseforge-key" name="curseforge_api_key" value="' + attr((config.mods && config.mods.curseforge_api_key) || "") + '" placeholder="CurseForge API key"><small>Required for CurseForge mod search.</small></div>' +
					'<div class="field"><label for="settings-web-address">Web address</label><input id="settings-web-address" name="web_address" value="' + attr(config.web.address) + '"><small>Restart amcl web to apply.</small></div>' +
					'<div class="field"><label for="settings-web-port">Web port</label><input id="settings-web-port" name="web_port" type="number" min="1" max="65535" value="' + attr(config.web.port) + '"><small>Restart amcl web to apply.</small></div>' +
					'<div class="field span-2"><label>Data directory</label><div class="row data-dir-row"><input value="' + attr(state.data.data_dir) + '" readonly><button class="btn btn-sm" type="button" data-action="edit-data-dir">' + escapeHTML(t("Change")) + '</button></div><small>' + escapeHTML(t("Default: {path}", { path: state.data.default_data_dir })) + "</small></div>" +
				"</div>" +
				'<p class="form-error" hidden></p>' +
				'<div class="form-actions"><button class="btn btn-primary" type="submit">Save settings</button></div>' +
			"</form>" +
			'<div class="panel"><div class="panel-head"><h2>Detected Java</h2><p>' + t("{n} installations", { n: javas.length }) + "</p></div>" + javaTable + "</div>";
	}

	function javaRowHTML(java, activePath) {
		var active = java.path === activePath;
		var action = active
			? '<span class="badge badge-accent">In use</span>'
			: '<button class="btn btn-sm" type="button" data-action="use-java" data-path="' + attr(java.path) + '">Use</button>';
		return '<tr data-java-row data-java-path="' + attr(java.path) + '"' + (active ? ' class="active"' : "") + '>' +
			'<td class="mono">' + escapeHTML(java.path) + "</td>" +
			"<td>Java " + java.major + "</td>" +
			"<td>" + escapeHTML(java.vendor || "—") + "</td>" +
			'<td class="actions" data-java-action>' + action + "</td>" +
		"</tr>";
	}

	function updateJavaRows(activePath) {
		$$("[data-java-row]").forEach(function (row) {
			var active = row.dataset.javaPath === activePath;
			row.classList.toggle("active", active);
			var action = row.querySelector("[data-java-action]");
			if (!action) {
				return;
			}
			if (active) {
				action.innerHTML = '<span class="badge badge-accent">In use</span>';
			} else {
				action.innerHTML = '<button class="btn btn-sm" type="button" data-action="use-java" data-path="' + attr(row.dataset.javaPath) + '">Use</button>';
			}
			i18n.apply(action);
		});
	}

	function viewInstanceMods(id) {
		var instance = instanceById(id);
		if (!instance) {
			return notFound("Instance not found", "This instance does not exist or has been deleted.", "#/instances", "Back to instances");
		}
		var header = '<p class="breadcrumb"><a href="#/instances">Instances</a><span>/</span><a href="#/instances/' + encodeURIComponent(instance.id) + '">' + escapeHTML(instance.name) + "</a><span>/</span><span>Mods</span></p>" +
			'<header class="page-head"><div><p class="eyebrow">Instance</p><h1>Mods</h1><p class="lead">' + escapeHTML(instance.name) + " · " + escapeHTML(instance.version) + " · " + escapeHTML(loaderLabel(instance)) + "</p></div>" +
				'<div class="head-actions"><a class="btn" href="#/instances/' + encodeURIComponent(instance.id) + '/edit">General</a><a class="btn" href="#/instances/' + encodeURIComponent(instance.id) + '">Back</a></div></header>';
		if (instance.loader === "vanilla") {
			return header + '<div class="empty"><h2>Mods disabled</h2><p>Vanilla instances cannot load mods. Use Fabric, Quilt, Forge or NeoForge.</p></div>';
		}
		return header +
			'<section class="panel"><div class="panel-head"><h2>Installed mods</h2>' +
				'<div class="panel-actions"><span class="muted mono" id="mod-installed-count">' + escapeHTML(installedModsCount(instance.id)) + "</span>" +
				'<button class="btn btn-primary btn-sm" type="button" data-action="open-mods" data-id="' + attr(instance.id) + '">Add mods</button></div>' +
			"</div>" +
				'<div id="mod-installed">' + installedModsHTML(instance.id) + "</div></section>";
	}

	function viewEdit(id) {
		var instance = instanceById(id);
		if (!instance) {
			return notFound("Instance not found", "This instance does not exist or has been deleted.", "#/instances", "Back to instances");
		}
		var account = accountById(instance.account_id);
		var accountLabel = account ? account.name : "Use default account";
		var javaValue = instance.java_path || "";
		return '<form id="instance-form" data-mode="edit" data-id="' + attr(instance.id) + '">' +
			'<p class="breadcrumb"><a href="#/instances">Instances</a><span>/</span><a href="#/instances/' + encodeURIComponent(instance.id) + '">' + escapeHTML(instance.name) + "</a><span>/</span><span>General</span></p>" +
			'<header class="page-head"><div><p class="eyebrow">Instance settings</p><h1>General</h1><p class="lead">' + escapeHTML(instance.name) + "</p></div>" +
				'<div class="head-actions"><a class="btn" href="#/instances/' + encodeURIComponent(instance.id) + '">Cancel</a><button class="btn btn-primary" type="submit">Save changes</button></div></header>' +
			'<section class="panel" id="edit-general"><div class="panel-head"><h2>General</h2></div><div class="form-grid">' +
				'<div class="field span-2"><label for="field-name">Name</label><input id="field-name" name="name" required maxlength="64" value="' + attr(instance.name) + '"></div>' +
				'<div class="field"><label for="field-version-button">Minecraft version</label>' + pickerField("version", instance.version, instance.version, false) + "</div>" +
				'<div class="field"><label for="field-loader-button">Loader</label>' + pickerField("loader", instance.loader, loaderTypeLabel(instance.loader), false) + "</div>" +
				'<div class="field"><label for="field-loader_version-button">Loader version</label>' + pickerField("loader_version", instance.loader_version || "", instance.loader_version || "Bundled with Vanilla", instance.loader === "vanilla") + '<small id="loader-hint"></small></div>' +
			"</div></section>" +
			'<section class="panel" id="edit-runtime"><div class="panel-head"><h2>Runtime</h2></div><div class="form-grid">' +
				'<div class="field"><label for="field-memory">Maximum memory (MiB)</label><input id="field-memory" name="memory_mb" type="number" min="256" max="65536" value="' + attr(instance.memory_mb) + '"></div>' +
				'<div class="field"><label for="field-min-memory">Initial memory (MiB)</label><input id="field-min-memory" name="min_memory_mb" type="number" min="0" max="65536" value="' + attr(instance.min_memory_mb) + '"></div>' +
				'<div class="field span-2"><label for="field-java_path-button">Java</label>' + pickerField("java_path", javaValue, javaValue || "Auto-detect", false) + "</div>" +
			"</div></section>" +
			'<section class="panel" id="edit-window"><div class="panel-head"><h2>Window</h2></div><div class="form-grid">' +
				'<div class="field"><label for="field-width">Window width</label><input id="field-width" name="width" type="number" min="0" max="16384" value="' + attr(instance.width || DEFAULTS.width) + '"></div>' +
				'<div class="field"><label for="field-height">Window height</label><input id="field-height" name="height" type="number" min="0" max="16384" value="' + attr(instance.height || DEFAULTS.height) + '"></div>' +
				'<div class="field span-2"><label class="check"><input id="field-fullscreen" name="fullscreen" type="checkbox"' + (instance.fullscreen ? " checked" : "") + '><span>Start fullscreen</span></label></div>' +
			"</div></section>" +
			'<section class="panel" id="edit-server"><div class="panel-head"><h2>Server</h2></div><div class="field"><label for="field-server">Server</label><input id="field-server" name="server" value="' + attr(instance.server) + '" placeholder="mc.example.net or mc.example.net:25565"><small>Optional. The client joins this address after start.</small></div></section>' +
			'<section class="panel" id="edit-account"><div class="panel-head"><h2>Account</h2></div><div class="field"><label for="field-account_id-button">Account</label>' + pickerField("account_id", instance.account_id || "", accountLabel, false) + "</div></section>" +
			'<p class="form-error" hidden></p>' +
			'<div class="form-actions"><a class="btn" href="#/instances/' + encodeURIComponent(instance.id) + '">Cancel</a><button class="btn btn-primary" type="submit">Save changes</button></div>' +
		"</form>";
	}

	function viewJob(id) {
		var job = state.jobs.get(id);
		if (!job) {
			return notFound("Job not found", "This task is no longer available.", "#/", "Back to overview");
		}
		return '' +
			'<p class="breadcrumb"><a href="#/">Overview</a><span>/</span><span>Activity</span></p>' +
			'<header class="page-head"><div><p class="eyebrow">' + escapeHTML(jobLabel(job.kind)) + "</p><h1>" + escapeHTML(job.target || job.id) + "</h1>" +
				'<p class="lead">' + escapeHTML(job.message || job.stage || "") + "</p></div>" +
				'<div class="head-actions">' + ((job.status === "running" || job.status === "queued") ? '<button class="btn btn-danger" type="button" data-action="cancel-job" data-id="' + attr(job.id) + '">' + ICONS.cancel + "Cancel task</button>" : "") +
				(job.instance_id ? '<a class="btn" href="#/instances/' + encodeURIComponent(job.instance_id) + '">Open instance</a>' : "") + "</div></header>" +
			progressHTML(job) +
			(job.error ? '<p class="form-error">' + escapeHTML(job.error) + "</p>" : "") +
			consoleHTML(job, false);
	}

	function notFound(title, text, href, label) {
		return '<div class="empty" style="margin-top:12vh"><h2>' + escapeHTML(title) + "</h2><p>" + escapeHTML(text) + '</p><div class="btn-line"><a class="btn btn-primary" href="' + attr(href) + '">' + escapeHTML(label) + "</a></div></div>";
	}

	/* ---------------------------------------------------------------------
	 * data loading
	 * ------------------------------------------------------------------- */

	function refreshState() {
		if (state.refreshPromise) {
			state.refreshQueued = true;
			return state.refreshPromise;
		}
		state.refreshPromise = api("/api/state").then(function (data) {
			state.data = data;
			(data.jobs || []).forEach(function (job) {
				state.jobs.set(job.id, Object.assign({}, state.jobs.get(job.id) || {}, job));
			});
			renderSidebar();
			renderTransfers();
			return data;
		}).finally(function () {
			state.refreshPromise = null;
			if (state.refreshQueued) {
				state.refreshQueued = false;
				refreshState().catch(function () { });
			}
		});
		return state.refreshPromise;
	}

	function loadVersions(all) {
		if (state.versionsPromise) {
			return state.versionsPromise;
		}
		state.versionsLoading = true;
		state.versionsError = "";
		state.versionsPromise = api("/api/versions?all=" + (all ? "1" : "0")).then(function (data) {
			state.versions = data.versions || [];
			state.versionsAll = Boolean(data.all);
		}).catch(function (error) {
			state.versionsError = error.message;
			state.versions = null;
			throw error;
		}).finally(function () {
			state.versionsLoading = false;
			state.versionsPromise = null;
		});
		return state.versionsPromise;
	}

	function fetchLoaderVersions(loader, version) {
		var key = loader + "/" + version;
		if (state.loaderCache.has(key)) {
			return Promise.resolve(state.loaderCache.get(key));
		}
		return api("/api/loaders/" + encodeURIComponent(loader) + "/" + encodeURIComponent(version)).then(function (data) {
			var versions = data.versions || [];
			state.loaderCache.set(key, versions);
			return versions;
		});
	}

	function loadJobLog(jobID) {
		if (!jobID) {
			return Promise.resolve([]);
		}
		if (state.logs.has(jobID)) {
			return Promise.resolve(state.logs.get(jobID));
		}
		return api("/api/jobs/" + encodeURIComponent(jobID)).then(function (data) {
			var lines = data && data.job && data.job.logs ? data.job.logs : [];
			state.logs.set(jobID, lines);
			return lines;
		}).catch(function (error) {
			state.logs.set(jobID, [t("Could not load console output: {error}", { error: error.message })]);
			return state.logs.get(jobID);
		});
	}

	function providerLabel(value) {
		return value === "curseforge" ? "CurseForge" : "Modrinth";
	}

	function closeSelectPopover() {
		state.selectPopover = null;
		$("#select-popover").hidden = true;
		$("#select-popover").replaceChildren();
	}

	function openSelectPopover(anchor, options, selected, onSelect) {
		var popover = $("#select-popover");
		state.selectPopover = { onSelect: onSelect };
		popover.replaceChildren(tHTML(options.map(function (item) {
			return '<button class="select-option' + (item.value === selected ? " selected" : "") + (item.danger ? " danger" : "") + '" type="button" data-select-value="' + attr(item.value) + '">' + escapeHTML(t(item.label)) + "</button>";
		}).join("")));
		popover.hidden = false;
		var rect = anchor.getBoundingClientRect();
		var width = Math.max(rect.width, 180);
		popover.style.width = width + "px";
		popover.style.left = Math.max(8, Math.min(rect.left, window.innerWidth - width - 8)) + "px";
		popover.style.top = (rect.bottom + 6) + "px";
		var height = popover.offsetHeight;
		if (rect.bottom + 6 + height > window.innerHeight - 8) {
			popover.style.top = Math.max(8, rect.top - height - 6) + "px";
		}
	}

	function cssEscape(value) {
		if (window.CSS && CSS.escape) {
			return CSS.escape(value);
		}
		return String(value).replace(/["\\]/g, "\\$&");
	}

	function highlightSearch(text, query) {
		var value = String(text == null ? "" : text);
		var needle = String(query || "").trim().toLowerCase();
		if (!needle) {
			return escapeHTML(value);
		}
		var lower = value.toLowerCase();
		var builder = "";
		var index = 0;
		while (true) {
			var at = lower.indexOf(needle, index);
			if (at < 0) {
				builder += escapeHTML(value.slice(index));
				break;
			}
			builder += escapeHTML(value.slice(index, at));
			builder += "<mark>" + escapeHTML(value.slice(at, at + needle.length)) + "</mark>";
			index = at + needle.length;
		}
		return builder;
	}

	function renderConsole(jobID, focusMatch) {
		var element = document.querySelector('[data-log="' + cssEscape(jobID) + '"]');
		if (!element) {
			return;
		}
		var lines = state.logs.get(jobID) || [];
		if (!lines.length) {
			element.innerHTML = consoleEmptyHTML(t("No console output was recorded."));
			updateConsoleCount(element, []);
			return;
		}
		element.innerHTML = lines.map(function (line) {
			var dim = state.consoleQuery && !matchesSearch(line, state.consoleQuery);
			return '<div class="console-line' + (dim ? " dim" : "") + '">' + highlightSearch(line, state.consoleQuery) + "</div>";
		}).join("");
		updateConsoleCount(element, lines);
		if (focusMatch && state.consoleQuery) {
			var match = element.querySelector("mark");
			if (match) {
				match.scrollIntoView({ block: "center" });
				return;
			}
		}
		element.scrollTop = element.scrollHeight;
	}

	function hydrateConsole(jobID) {
		if (!jobID) {
			return;
		}
		loadJobLog(jobID).then(function () {
			renderConsole(jobID, false);
		});
	}

	function appendLog(jobID, line) {
		var lines = state.logs.get(jobID) || [];
		lines.push(line);
		if (lines.length > 2000) {
			lines = lines.slice(lines.length - 2000);
		}
		state.logs.set(jobID, lines);
		var element = document.querySelector('[data-log="' + cssEscape(jobID) + '"]');
		if (!element) {
			return;
		}
		var empty = element.querySelector(".console-empty");
		if (empty) {
			element.innerHTML = "";
		}
		var atBottom = element.scrollTop + element.clientHeight >= element.scrollHeight - 24;
		var dim = state.consoleQuery && !matchesSearch(line, state.consoleQuery);
		var row = document.createElement("div");
		row.className = "console-line" + (dim ? " dim" : "");
		row.innerHTML = highlightSearch(line, state.consoleQuery);
		element.appendChild(row);
		while (element.children.length > 2000) {
			element.removeChild(element.firstChild);
		}
		updateConsoleCount(element, lines);
		if (!state.consoleQuery && atBottom) {
			element.scrollTop = element.scrollHeight;
		}
	}

	function updateConsoleCount(element, lines) {
		var counter = element.parentElement.querySelector("#console-match-count");
		if (!counter) {
			return;
		}
		if (!state.consoleQuery) {
			counter.textContent = "";
			return;
		}
		var matches = lines.filter(function (line) {
			return matchesSearch(line, state.consoleQuery);
		}).length;
		counter.textContent = matches + " / " + lines.length;
	}


	/* ---------------------------------------------------------------------
	 * actions
	 * ------------------------------------------------------------------- */

	function startInstall(id) {
		return api("/api/instances/" + encodeURIComponent(id) + "/install", { method: "POST" }).then(function (data) {
			if (data && data.job) {
				state.jobs.set(data.job.id, data.job);
			}
			toast("Install started", "success");
			return refreshState().then(function () {
				navigate("/instances/" + encodeURIComponent(id));
				render();
			});
		});
	}

	function startLaunch(id) {
		var instance = instanceById(id);
		if (!state.data.accounts.length) {
			toast("Add an account before launching", "warning");
			navigate("/accounts");
			return Promise.resolve();
		}
		var payload = { account_id: instance && instance.account_id ? instance.account_id : "" };
		return api("/api/instances/" + encodeURIComponent(id) + "/launch", { method: "POST", body: payload }).then(function (data) {
			if (data && data.job) {
				state.jobs.set(data.job.id, data.job);
			}
			toast("Launch started", "success");
			return refreshState().then(function () {
				navigate("/instances/" + encodeURIComponent(id));
				render();
			});
		});
	}

	function stopInstance(id) {
		return api("/api/instances/" + encodeURIComponent(id) + "/stop", { method: "POST" }).then(function () {
			toast("Stop requested", "success");
			window.setTimeout(function () {
				refreshState().then(render).catch(function () { });
			}, 800);
		});
	}

	function deleteInstance(id, deleteFiles) {
		var url = "/api/instances/" + encodeURIComponent(id) + (deleteFiles ? "?files=1" : "");
		return api(url, { method: "DELETE" }).then(function () {
			closeModal();
			toast("Instance deleted", "success");
			return refreshState().then(function () {
				navigate("/instances");
				render();
			});
		});
	}

	/* ---------------------------------------------------------------------
	 * modals
	 * ------------------------------------------------------------------- */

	function openModal(title, body) {
		var titleElement = $("#modal-title");
		titleElement.textContent = title;
		i18n.apply(titleElement);
		$("#modal-body").replaceChildren(tHTML(body));
		var backdrop = $("#modal-backdrop");
		backdrop.hidden = false;
		document.body.classList.add("modal-open");
		var first = $("#modal-body input, #modal-body select, #modal-body button");
		if (first) {
			first.focus();
		}
	}

	function closeModal() {
		if (state.loginTimer) {
			window.clearInterval(state.loginTimer);
			state.loginTimer = 0;
		}
		state.loginJob = "";
		closePicker();
		$("#modal-backdrop").hidden = true;
		$("#modal-body").innerHTML = "";
		document.body.classList.remove("modal-open");
	}

	function suggestedInstanceName(version, loader, loaderVersion) {
		if (!version) {
			return "";
		}
		var base = version;
		if (loader && loader !== "vanilla") {
			base += "-" + loader;
			if (loaderVersion) {
				base += "-" + loaderVersion;
			}
		}
		var existing = new Set(state.data.instances.map(function (item) {
			return item.name.toLowerCase();
		}));
		if (!existing.has(base.toLowerCase())) {
			return base;
		}
		var index = 1;
		while (existing.has((base + "-" + index).toLowerCase())) {
			index += 1;
		}
		return base + "-" + index;
	}

	function updateSuggestedName() {
		var form = $("#instance-form");
		if (!form || form.dataset.mode !== "create" || form.dataset.nameEdited === "1") {
			return;
		}
		var name = $("#field-name");
		var version = $("#field-version");
		var loader = $("#field-loader");
		var loaderVersion = $("#field-loader_version");
		if (!name || !version) {
			return;
		}
		name.value = suggestedInstanceName(
			version.value.trim(),
			loader ? loader.value : "vanilla",
			loaderVersion ? loaderVersion.value : ""
		);
	}

	function openInstanceModal(presetVersion) {
		var start = function () {
			var versions = state.versions || [];
			var current = presetVersion || (versions.length ? versions[0].id : "");
			var body = '' +
				'<form id="instance-form" data-mode="create" data-id="">' +
					'<div class="form-grid">' +
						'<div class="field span-2"><label for="field-name">Name</label><input id="field-name" name="name" required maxlength="64" placeholder="My survival world"></div>' +
						'<div class="field"><label for="field-version-button">Minecraft version</label>' + pickerField("version", current, current || "Select version", false) + '<small>Pick a release from the version list.</small></div>' +
						'<div class="field"><label for="field-loader-button">Loader</label>' + pickerField("loader", "vanilla", "Vanilla", false) + "</div>" +
						'<div class="field"><label for="field-loader_version-button">Loader version</label>' + pickerField("loader_version", "", "Bundled with Vanilla", true) + '<small id="loader-hint">Vanilla needs no loader version.</small></div>' +
						'<div class="field"><label for="field-memory">Maximum memory (MiB)</label><input id="field-memory" name="memory_mb" type="number" min="256" max="65536" value="' + DEFAULTS.memory + '"></div>' +
						'<div class="field"><label for="field-min-memory">Initial memory (MiB)</label><input id="field-min-memory" name="min_memory_mb" type="number" min="0" max="65536" value="' + DEFAULTS.minMemory + '"></div>' +
						'<div class="field"><label for="field-width">Window width</label><input id="field-width" name="width" type="number" min="0" max="16384" value="' + DEFAULTS.width + '"></div>' +
						'<div class="field"><label for="field-height">Window height</label><input id="field-height" name="height" type="number" min="0" max="16384" value="' + DEFAULTS.height + '"></div>' +
						'<div class="field span-2"><label for="field-server">Server</label><input id="field-server" name="server" placeholder="mc.example.net or mc.example.net:25565"><small>Optional. The client joins this address after start.</small></div>' +
						'<div class="field"><label for="field-account_id-button">Account</label>' + pickerField("account_id", "", "Use default account", false) + "</div>" +
						'<div class="field"><label for="field-java_path-button">Java</label>' + pickerField("java_path", "", "Auto-detect", false) + "</div>" +
						'<div class="field span-2"><label class="check"><input id="field-fullscreen" name="fullscreen" type="checkbox" checked><span>Start fullscreen</span></label></div>' +
					"</div>" +
					'<p class="form-error" hidden></p>' +
					'<div class="form-actions"><button class="btn" type="button" data-action="close-modal">Cancel</button><button class="btn btn-primary" type="submit">Create instance</button></div>' +
				"</form>";
			openModal("New instance", body);
			updateSuggestedName();
		};

		if (state.versions === null) {
			loadVersions(state.versionsAll).then(start).catch(function (error) {
				toast(t("Could not load versions: {error}", { error: error.message }), "error");
				start();
			});
		} else {
			start();
		}
	}

	function populateLoaderOptions(loader, version, selected) {
		var hidden = $("#field-loader_version");
		var hint = $("#loader-hint");
		if (!hidden || !hint) {
			return;
		}
		state.loaderOptions = [];
		state.loaderContext = null;
		if (loader === "vanilla" || !version) {
			setPickerValue("loader_version", "", "Bundled with Vanilla", true);
			hint.textContent = t("Vanilla needs no loader version.");
			i18n.apply(hint);
			return;
		}

		setPickerValue("loader_version", "", "Loading…", true);
		hint.textContent = t("Loading {loader} builds…", { loader: loaderName(loader) });
		i18n.apply(hint);
		fetchLoaderVersions(loader, version).then(function (versions) {
			if ($("#field-loader") && $("#field-loader").value !== loader) {
				return;
			}
			if ($("#field-version") && $("#field-version").value.trim() !== version) {
				return;
			}
			if (!versions.length) {
				setPickerValue("loader_version", "", "No builds found for this version.", true);
				hint.textContent = t("No builds found for this version.");
				i18n.apply(hint);
				return;
			}

			state.loaderOptions = versions;
			state.loaderContext = { loader: loader, version: version };
			var chosen = versions.some(function (item) { return item.version === selected; }) ? selected : "";
			if (!chosen) {
				var stable = versions.find(function (item) { return item.stable; }) || versions[0];
				chosen = stable.version;
			}
			setPickerValue("loader_version", chosen, chosen, false);
			hint.textContent = t("{n} builds available", { n: versions.length });
			i18n.apply(hint);
		}).catch(function (error) {
			setPickerValue("loader_version", "", "Unavailable", true);
			hint.textContent = t("Could not load builds: {error}", { error: error.message });
			i18n.apply(hint);
		});
	}

	function openVersionPicker() {
		var open = function () {
			var current = $("#field-version") ? $("#field-version").value : "";
			var options = (state.versions || []).map(function (version) {
				return { value: version.id, label: version.id, type: version.type, date: formatDate(version.release_time) };
			});
			if (current && !options.some(function (item) { return item.value === current; })) {
				options.unshift({ value: current, label: current, type: "", date: "" });
			}
			openPicker({
				title: "Select Minecraft version",
				search: "Search versions",
				options: options,
				selected: current,
				onSelect: function (value) {
					setPickerValue("version", value, value, false);
					var loader = $("#field-loader");
					if (loader && loader.value !== "vanilla") {
						populateLoaderOptions(loader.value, value, "");
					}
				}
			});
		};
		if (state.versions === null) {
			loadVersions(state.versionsAll).then(open).catch(function (error) {
				toast(t("Could not load versions: {error}", { error: error.message }), "error");
			});
		} else {
			open();
		}
	}

	function openLoaderPicker() {
		var loaderSelect = $("#field-loader");
		var versionInput = $("#field-version");
		if (!loaderSelect || !versionInput || loaderSelect.value === "vanilla") {
			return;
		}
		var loader = loaderSelect.value;
		var version = versionInput.value.trim();
		var current = $("#field-loader_version") ? $("#field-loader_version").value : "";
		var open = function (versions) {
			openPicker({
				title: "Select {loader} version",
				titleVars: { loader: loaderName(loader) },
				search: "Search builds",
				options: versions.map(function (item) {
					return { value: item.version, label: item.version, stable: item.stable };
				}),
				selected: current,
				onSelect: function (value) {
					setPickerValue("loader_version", value, value, false);
				}
			});
		};
		if (state.loaderContext && state.loaderContext.loader === loader && state.loaderContext.version === version && state.loaderOptions.length) {
			open(state.loaderOptions);
			return;
		}
		fetchLoaderVersions(loader, version).then(open).catch(function (error) {
			toast(t("Could not load builds: {error}", { error: error.message }), "error");
		});
	}


	function openLoaderTypePicker() {
		var hidden = $("#field-loader");
		var anchor = $("#field-loader-button");
		var current = hidden ? hidden.value : "vanilla";
		if (!anchor) {
			return;
		}
		openSelectPopover(anchor, LOADERS.map(function (value) {
			return { value: value, label: loaderTypeLabel(value) };
		}), current, function (value) {
			setPickerValue("loader", value, loaderTypeLabel(value), false);
			var version = $("#field-version");
			populateLoaderOptions(value, version ? version.value.trim() : "", "");
		});
	}

	function openAccountPicker() {
		var hidden = $("#field-account_id");
		var current = hidden ? hidden.value : "";
		var options = [{ value: "", label: "Use default account" }];
		state.data.accounts.forEach(function (account) {
			options.push({ value: account.id, label: account.name, meta: account.type });
		});
		openPicker({
			title: "Select account",
			search: "Search accounts",
			searchable: state.data.accounts.length > 5,
			options: options,
			selected: current,
			onSelect: function (value) {
				var selected = value ? accountById(value) : null;
				setPickerValue("account_id", value, selected ? selected.name : "Use default account", false);
			}
		});
	}

	function openJavaPicker() {
		var hidden = $("#field-java_path");
		var current = hidden ? hidden.value : "";
		var options = [{ value: "", label: "Auto-detect" }];
		state.data.javas.forEach(function (java) {
			options.push({
				value: java.path,
				label: java.path,
				meta: "Java " + java.major + (java.vendor ? " · " + java.vendor : "")
			});
		});
		if (current && !options.some(function (item) { return item.value === current; })) {
			options.push({ value: current, label: current });
		}
		openPicker({
			title: "Select Java",
			search: "Search Java installations",
			searchable: state.data.javas.length > 5,
			options: options,
			selected: current,
			allowCustom: true,
			customPlaceholder: "Custom Java path",
			onSelect: function (value) {
				setPickerValue("java_path", value, value || "Auto-detect", false);
			}
		});
	}

	function openMirrorPicker() {
		var hidden = $("#field-mirror");
		var current = hidden ? hidden.value : "mojang";
		openPicker({
			title: "Select download source",
			searchable: false,
			options: MIRRORS.slice(),
			selected: current,
			onSelect: function (value) {
				setPickerValue("mirror", value, mirrorLabel(value), false);
			}
		});
	}

	function openPickerForField(field) {
		switch (field) {
			case "version":
				openVersionPicker();
				break;
			case "loader_version":
				openLoaderPicker();
				break;
			case "loader":
				openLoaderTypePicker();
				break;
			case "account_id":
				openAccountPicker();
				break;
			case "java_path":
				openJavaPicker();
				break;
			case "mirror":
				openMirrorPicker();
				break;
		}
	}

	function openDeleteModal(instance) {
		openModal("Delete instance", '' +
			'<form id="delete-instance-form" data-id="' + attr(instance.id) + '">' +
				'<p style="margin-top:0">' + escapeHTML(t("Delete {name}? This removes the instance from the launcher.", { name: instance.name })) + "</p>" +
				'<label class="check"><input name="delete_files" type="checkbox"><span>Also delete the game directory<small class="mono">' + escapeHTML(instance.game_dir) + "</small></span></label>" +
				'<p class="form-error" hidden></p>' +
				'<div class="form-actions"><button class="btn" type="button" data-action="close-modal">Cancel</button><button class="btn btn-danger" type="submit">Delete instance</button></div>' +
			"</form>");
	}

	function openDataDirModal() {
		var current = state.data.data_dir || "";
		var fallback = state.data.default_data_dir || "";
		var source = state.data.data_dir_source || "";
		var note = source === "flag" || source === "env"
			? '<p class="form-error">' + escapeHTML(t("This launch is overridden by --data-dir or AMCL_DATA_DIR.")) + "</p>"
			: "";
		openModal("Data directory", '' +
			'<form id="data-dir-form">' +
				'<div class="field"><label for="data-dir-input">' + escapeHTML(t("Root directory")) + '</label>' +
					'<input id="data-dir-input" name="path" value="' + attr(current) + '" placeholder="' + attr(fallback) + '" autocomplete="off">' +
					'<small>' + escapeHTML(t("Default: {path}", { path: fallback })) + "</small></div>" +
				note +
				'<p class="muted">' + escapeHTML(t("Instances, libraries, assets and versions are stored here. Restart amcl web to apply; existing files are not moved.")) + "</p>" +
				'<p class="form-error" hidden></p>' +
				'<div class="form-actions"><button class="btn" type="button" data-action="use-default-data-dir">' + escapeHTML(t("Use default")) + '</button><button class="btn btn-primary" type="submit">' + escapeHTML(t("Save")) + "</button></div>" +
			"</form>");
	}

	function openModUpdateModal(instanceID, updates) {
		if (!updates.length) {
			toast("All mods are up to date.", "success");
			return;
		}
		state.pendingModUpdates = { instanceID: instanceID, updates: updates };
		var rows = updates.map(function (update, index) {
			var label = update.name || update.filename;
			return '<label class="check mod-update-row"><input type="checkbox" name="update" value="' + index + '" checked>' +
				'<span><strong>' + escapeHTML(label) + '</strong><small class="mono">' +
					escapeHTML(update.current_version || "") + " → " + escapeHTML(update.latest_version || "") +
				"</small></span></label>";
		}).join("");
		openModal("Update mods", '' +
			'<form id="mod-update-form">' +
				'<p style="margin-top:0">' + escapeHTML(t("Select the mods to update.")) + "</p>" +
				'<div class="mod-update-list">' + rows + "</div>" +
				'<label class="check mod-update-deps"><input id="mod-update-dependencies" type="checkbox" checked><span>' + escapeHTML(t("Also update required dependencies")) + "</span></label>" +
				'<p class="form-error" hidden></p>' +
				'<div class="form-actions"><button class="btn" type="button" data-action="close-modal">' + escapeHTML(t("Cancel")) + '</button><button class="btn btn-primary" type="submit">' + escapeHTML(t("Update")) + "</button></div>" +
			"</form>");
	}

	function openDeleteModsModal(instanceID, filenames) {
		var label = filenames.length === 1
			? filenames[0].replace(/\.disabled$/i, "")
			: t("{n} mods", { n: filenames.length });
		openModal(filenames.length === 1 ? "Delete mod" : "Delete mods", '' +
			'<form id="mod-delete-form" data-id="' + attr(instanceID) + '">' +
				filenames.map(function (filename) {
					return '<input type="hidden" name="filename" value="' + attr(filename) + '">';
				}).join("") +
				'<p style="margin-top:0">' + escapeHTML(t("Delete {name}? The file is removed from the instance.", { name: label })) + "</p>" +
				'<p class="form-error" hidden></p>' +
				'<div class="form-actions"><button class="btn" type="button" data-action="close-modal">Cancel</button><button class="btn btn-danger" type="submit">Delete mod</button></div>' +
			"</form>");
	}

	function openOfflineModal() {
		openModal("Add offline account", '' +
			'<form id="offline-form">' +
				'<div class="field"><label for="offline-name">Player name</label><input id="offline-name" name="name" required maxlength="16" placeholder="Steve"><small>Offline mode works on servers that do not verify accounts.</small></div>' +
				'<p class="form-error" hidden></p>' +
				'<div class="form-actions"><button class="btn" type="button" data-action="close-modal">Cancel</button><button class="btn btn-primary" type="submit">Add account</button></div>' +
			"</form>");
	}

	function openMicrosoftModal() {
		var configured = Boolean(state.data.config.auth && state.data.config.auth.microsoft_client_id);
		openModal("Microsoft sign-in", '' +
			'<form id="microsoft-form">' +
				(!configured ? '<div class="field"><label for="ms-client-id">Azure public client id</label><input id="ms-client-id" name="client_id" placeholder="00000000-0000-0000-0000-000000000000"><small>Also saved in Settings for later sign-ins.</small></div>' : '<p class="muted" style="margin-top:0">The launcher will request a device code. Open the Microsoft page, enter the code and approve the sign-in.</p>') +
				'<p class="form-error" hidden></p>' +
				'<div id="ms-login-state"></div>' +
				'<div class="form-actions"><button class="btn" type="button" data-action="close-modal">Close</button><button class="btn btn-primary" type="submit">Start sign-in</button></div>' +
			"</form>");
	}

	function renderLoginState(job) {
		var container = $("#ms-login-state");
		if (!container) {
			return;
		}
		var form = $("#microsoft-form");
		var code = job.device_code;
		var html = "";
		if (code) {
			html += '<div class="device-code mt-16">' +
				"<p style=\"margin:0\" class=\"muted\">Open the link below and enter this code:</p>" +
				'<div class="code">' + escapeHTML(code.user_code) + "</div>" +
				'<a class="url" href="' + attr(code.verification_uri) + '" target="_blank" rel="noopener">' + escapeHTML(code.verification_uri) + "</a>" +
				"</div>";
		}
		html += '<div class="row mt-16">' + statusBadge(job.status) + '<span class="muted">' + escapeHTML(job.message || job.stage || "Waiting for Microsoft…") + "</span></div>";
		if (job.error) {
			html += '<p class="form-error">' + escapeHTML(job.error) + "</p>";
		}
		container.replaceChildren(tHTML(html));
		if (form) {
			var submit = form.querySelector('button[type="submit"]');
			if (submit) {
				submit.disabled = job.status === "running" || job.status === "queued";
			}
		}
	}

	function watchLoginJob(jobID) {
		state.loginJob = jobID;
		if (state.loginTimer) {
			window.clearInterval(state.loginTimer);
		}
		var tick = function () {
			api("/api/jobs/" + encodeURIComponent(jobID)).then(function (data) {
				var job = data.job;
				state.jobs.set(job.id, job);
				if (state.loginJob === jobID) {
					renderLoginState(job);
				}
				if (job.status === "succeeded" || job.status === "failed" || job.status === "cancelled") {
					window.clearInterval(state.loginTimer);
					state.loginTimer = 0;
					refreshState().then(function () {
						if (job.status === "succeeded") {
							toast("Microsoft account added", "success");
						}
					}).catch(function () { });
				}
			}).catch(function () {
				/* keep polling */
			});
		};
		tick();
		state.loginTimer = window.setInterval(tick, 1200);
	}

	/* ---------------------------------------------------------------------
	 * events
	 * ------------------------------------------------------------------- */

	function setLive(ok) {
		state.live = ok;
		var pill = $("#live-pill");
		var text = $("#live-text");
		if (!pill || !text) {
			return;
		}
		pill.classList.toggle("ok", ok);
		pill.classList.toggle("off", !ok);
		text.textContent = ok ? "Live" : "Reconnecting";
		i18n.apply(pill);
	}

	function connectEvents() {
		if (!window.EventSource) {
			setLive(false);
			return;
		}
		var source = new EventSource("/api/events");
		source.onopen = function () {
			setLive(true);
		};
		source.onerror = function () {
			setLive(false);
		};
		source.addEventListener("ready", function () {
			setLive(true);
		});
		source.onmessage = function (event) {
			var data;
			try {
				data = JSON.parse(event.data);
			} catch (error) {
				return;
			}
			handleEvent(data);
		};
	}

	function handleEvent(event) {
		if (event.type === "job" && event.job) {
			var previous = state.jobs.get(event.job.id);
			var merged = Object.assign({}, previous || {}, event.job);
			state.jobs.set(merged.id, merged);
			updateJobDOM(merged);
			renderTransfers();
			if (!previous && state.active.name === "tasks") {
				render();
			}
			if (state.loginJob === merged.id && $("#ms-login-state")) {
				renderLoginState(merged);
			}
			if (previous && previous.status !== merged.status && isTerminal(merged.status)) {
				if (merged.kind === "mod" || merged.kind === "mod-update") {
					if (merged.status === "succeeded") {
						toast(merged.kind === "mod-update" ? "Mods updated. Restart the game to load them." : "Mod installed. Restart the game to load it.", "success");
					} else if (merged.error) {
						toast(merged.error, "error");
					}
					if (merged.instance_id) {
						state.modUpdates.delete(merged.instance_id);
						loadInstalledMods(merged.instance_id, true);
						if (state.active.name === "mods" && state.active.id === merged.instance_id) {
							loadModUpdates(merged.instance_id, true);
						}
					}
				}
				refreshState().then(function () {
					if (state.active.name === "instance" || state.active.name === "job" || state.active.name === "overview" || state.active.name === "tasks") {
						render();
					}
				}).catch(function () { });
			}
		} else if (event.type === "log" && event.job) {
			appendLog(event.job.id, event.line || "");
		} else if (event.type === "device_code" && event.device_code) {
			if (event.job && state.jobs.has(event.job.id)) {
				var job = state.jobs.get(event.job.id);
				job.device_code = event.device_code;
				state.jobs.set(job.id, job);
				if (state.loginJob === job.id) {
					renderLoginState(job);
				}
			}
		}
	}

	function isTerminal(status) {
		return status === "succeeded" || status === "failed" || status === "cancelled";
	}

	function updateJobDOM(job) {
		var fill = document.querySelector('[data-job-fill="' + cssEscape(job.id) + '"]');
		if (fill) {
			fill.style.width = progressPercent(job).toFixed(1) + "%";
		}
		var stage = document.querySelector('[data-progress-job="' + cssEscape(job.id) + '"] .progress-stage');
		if (stage) {
			stage.textContent = job.stage || job.status || "";
			i18n.apply(stage);
		}
		var message = document.querySelector('[data-job-message="' + cssEscape(job.id) + '"]');
		if (message) {
			message.textContent = job.message || "";
			i18n.apply(message);
		}
		var status = document.querySelector('[data-job-status="' + cssEscape(job.id) + '"]');
		if (status) {
			status.innerHTML = statusBadge(job.status);
			i18n.apply(status);
		}
		var meta = document.querySelector('[data-progress-job="' + cssEscape(job.id) + '"] .progress-meta span:first-child');
		if (meta) {
			meta.textContent = progressText(job);
			i18n.apply(meta);
		}
	}

	/* ---------------------------------------------------------------------
	 * forms
	 * ------------------------------------------------------------------- */

	function showFormError(form, message) {
		var element = form.querySelector(".form-error");
		if (!element) {
			toast(message, "error");
			return;
		}
		element.textContent = message;
		i18n.apply(element);
		element.hidden = false;
	}

	function setFormBusy(form, busy) {
		form.querySelectorAll("button, input, select").forEach(function (element) {
			if (element.tagName === "BUTTON" && element.type !== "submit" && element.dataset.action === "close-modal") {
				return;
			}
			element.disabled = busy ? true : element.dataset.locked === "1";
		});
	}

	function handleInstanceSubmit(form) {
		var data = new FormData(form);
		var loader = String(data.get("loader") || "vanilla");
		var existing = form.dataset.mode === "edit" ? instanceById(form.dataset.id) : null;
		var payload = Object.assign({}, existing || {});
		delete payload.running;
		Object.assign(payload, {
			name: String(data.get("name") || "").trim(),
			version: String(data.get("version") || "").trim(),
			loader: loader,
			loader_version: loader === "vanilla" ? "" : String(data.get("loader_version") || "").trim(),
			memory_mb: Number(data.get("memory_mb")) || DEFAULTS.memory,
			min_memory_mb: Number(data.get("min_memory_mb")) || 0,
			width: Number(data.get("width")) || 0,
			height: Number(data.get("height")) || 0,
			fullscreen: data.get("fullscreen") === "on",
			server: String(data.get("server") || "").trim(),
			account_id: String(data.get("account_id") || ""),
			java_path: String(data.get("java_path") || "").trim()
		});
		if (!payload.name || !payload.version) {
			showFormError(form, "Name and Minecraft version are required.");
			return;
		}
		if (loader !== "vanilla" && !payload.loader_version) {
			showFormError(form, "Choose a loader version or switch to Vanilla.");
			return;
		}
		setFormBusy(form, true);
		var method = existing ? "PUT" : "POST";
		var path = existing ? "/api/instances/" + encodeURIComponent(existing.id) : "/api/instances";
		api(path, { method: method, body: payload }).then(function (response) {
			var instance = response.instance;
			if (!$("#modal-backdrop").hidden) {
				closeModal();
			}
			toast(existing ? "Instance updated" : "Instance created", "success");
			return refreshState().then(function () {
				if (!existing && instance) {
					return startInstall(instance.id);
				}
				navigate("/instances/" + encodeURIComponent(instance.id));
				render();
			});
		}).catch(function (error) {
			showFormError(form, error.message);
			setFormBusy(form, false);
		});
	}

	function handleSettingsSubmit(form) {
		var data = new FormData(form);
		var config = JSON.parse(JSON.stringify(state.data.config));
		config.java_path = String(data.get("java_path") || "").trim();
		config.download.mirror = String(data.get("mirror") || "mojang");
		config.download.concurrency = Number(data.get("concurrency")) || 16;
		config.download.retries = Number(data.get("retries")) || 0;
		config.auth = config.auth || {};
		config.auth.microsoft_client_id = String(data.get("microsoft_client_id") || "").trim();
		config.mods = config.mods || {};
		config.mods.curseforge_api_key = String(data.get("curseforge_api_key") || "").trim();
		config.web.address = String(data.get("web_address") || "127.0.0.1").trim();
		config.web.port = Number(data.get("web_port")) || 3280;
		setFormBusy(form, true);
		api("/api/settings", { method: "PUT", body: config }).then(function () {
			toast("Settings saved", "success");
			return refreshState().then(render);
		}).catch(function (error) {
			showFormError(form, error.message);
			setFormBusy(form, false);
		});
	}

	function handleOfflineSubmit(form) {
		var data = new FormData(form);
		setFormBusy(form, true);
		api("/api/accounts/offline", { method: "POST", body: { name: String(data.get("name") || "") } }).then(function () {
			closeModal();
			toast("Offline account added", "success");
			return refreshState().then(render);
		}).catch(function (error) {
			showFormError(form, error.message);
			setFormBusy(form, false);
		});
	}

	function handleMicrosoftSubmit(form) {
		var data = new FormData(form);
		var clientID = String(data.get("client_id") || "").trim();
		var config = JSON.parse(JSON.stringify(state.data.config));
		if (clientID) {
			config.auth = config.auth || {};
			config.auth.microsoft_client_id = clientID;
			api("/api/settings", { method: "PUT", body: config }).then(function () {
				return refreshState();
			}).catch(function () { });
		}
		setFormBusy(form, true);
		api("/api/accounts/microsoft", { method: "POST", body: { client_id: clientID } }).then(function (response) {
			var job = response.job;
			state.jobs.set(job.id, job);
			watchLoginJob(job.id);
		}).catch(function (error) {
			showFormError(form, error.message);
			setFormBusy(form, false);
		});
	}

	function toggleMod(instanceID, filename, enabled) {
		return api("/api/instances/" + encodeURIComponent(instanceID) + "/mods/" + encodeURIComponent(filename), {
			method: "PATCH",
			body: { enabled: enabled }
		}).then(function () {
			toast(enabled ? "Mod enabled" : "Mod disabled", "success");
			state.modSelected.delete(modSelectionKey(instanceID, filename));
			loadInstalledMods(instanceID, true);
		}).catch(function (error) {
			toast(error.message, "error");
		});
	}

	function bulkModAction(op) {
		var instanceID = state.active.id;
		var files = selectedModFiles(instanceID);
		if (!files.length) {
			return;
		}
		if (op === "delete") {
			openDeleteModsModal(instanceID, files);
			return;
		}
		var enabled = op === "enable";
		Promise.all(files.map(function (filename) {
			return api("/api/instances/" + encodeURIComponent(instanceID) + "/mods/" + encodeURIComponent(filename), {
				method: "PATCH",
				body: { enabled: enabled }
			});
		})).then(function () {
			toast(enabled ? "Mods enabled" : "Mods disabled", "success");
			files.forEach(function (filename) {
				state.modSelected.delete(modSelectionKey(instanceID, filename));
			});
			loadInstalledMods(instanceID, true);
		}).catch(function (error) {
			toast(error.message, "error");
		});
	}

	function handleModUpdateSubmit(form) {
		var pending = state.pendingModUpdates;
		if (!pending) {
			return;
		}
		var selected = $$('input[name="update"]:checked', form).map(function (input) {
			return pending.updates[Number(input.value)];
		}).filter(Boolean);
		if (!selected.length) {
			showFormError(form, "Select at least one mod.");
			return;
		}
		var dependencies = $("#mod-update-dependencies", form).checked;
		setFormBusy(form, true);
		api("/api/instances/" + encodeURIComponent(pending.instanceID) + "/mods/update", {
			method: "POST",
			body: { updates: selected, dependencies: dependencies }
		}).then(function (data) {
			if (data && data.job) {
				state.jobs.set(data.job.id, data.job);
				renderTransfers();
			}
			state.pendingModUpdates = null;
			closeModal();
			toast("Update started", "success");
		}).catch(function (error) {
			showFormError(form, error.message);
			setFormBusy(form, false);
		});
	}

	function handleDataDir(form) {
		var value = String(new FormData(form).get("path") || "").trim();
		setFormBusy(form, true);
		api("/api/data-dir", { method: "PUT", body: { path: value } }).then(function (data) {
			state.data.data_dir_source = data.data_dir_source;
			state.data.default_data_dir = data.default_data_dir;
			closeModal();
			toast(data.restart_required ? "Saved. Restart amcl web to apply." : "Data directory saved.", "success");
		}).catch(function (error) {
			showFormError(form, error.message);
			setFormBusy(form, false);
		});
	}

	function handleDeleteMod(form) {
		var instanceID = form.dataset.id;
		var files = $$('input[name="filename"]', form).map(function (input) {
			return input.value;
		});
		if (!files.length) {
			return;
		}
		setFormBusy(form, true);
		Promise.all(files.map(function (filename) {
			return api("/api/instances/" + encodeURIComponent(instanceID) + "/mods/" + encodeURIComponent(filename), {
				method: "DELETE"
			});
		})).then(function () {
			closeModal();
			toast(files.length === 1 ? "Mod removed" : "Mods removed", "success");
			files.forEach(function (filename) {
				state.modSelected.delete(modSelectionKey(instanceID, filename));
			});
			loadInstalledMods(instanceID, true);
		}).catch(function (error) {
			showFormError(form, error.message);
			setFormBusy(form, false);
		});
	}

	function handleAccountDelete(form) {
		var id = form.dataset.id;
		setFormBusy(form, true);
		api("/api/accounts/" + encodeURIComponent(id), { method: "DELETE" }).then(function () {
			closeModal();
			toast("Account removed", "success");
			return refreshState().then(render);
		}).catch(function (error) {
			showFormError(form, error.message);
			setFormBusy(form, false);
		});
	}

	function handleDeleteInstance(form) {
		var data = new FormData(form);
		setFormBusy(form, true);
		deleteInstance(form.dataset.id, data.get("delete_files") === "on").catch(function (error) {
			showFormError(form, error.message);
			setFormBusy(form, false);
		});
	}

	/* ---------------------------------------------------------------------
	 * wiring
	 * ------------------------------------------------------------------- */

	function wire() {
		document.addEventListener("click", function (event) {
			var selectOption = event.target.closest("[data-select-value]");
			if (selectOption && state.selectPopover) {
				event.preventDefault();
				var selectCallback = state.selectPopover.onSelect;
				var selectValue = selectOption.dataset.selectValue;
				closeSelectPopover();
				selectCallback(selectValue);
				return;
			}
			if (state.selectPopover && !event.target.closest("#select-popover")) {
				closeSelectPopover();
			}
			var pickerOption = event.target.closest("[data-picker-option]");
			if (pickerOption && state.picker) {
				event.preventDefault();
				var pickerValue = pickerOption.dataset.pickerOption;
				var select = state.picker.onSelect;
				closePicker();
				if (select) {
					select(pickerValue);
				}
				return;
			}
			var pickerFieldButton = event.target.closest("[data-picker-field]");
			if (pickerFieldButton) {
				event.preventDefault();
				openPickerForField(pickerFieldButton.dataset.pickerField);
				return;
			}
			var customButton = event.target.closest("[data-picker-custom]");
			if (customButton && state.picker) {
				event.preventDefault();
				var customValue = $("#picker-custom-input").value.trim();
				if (!customValue) {
					return;
				}
				var customSelect = state.picker.onSelect;
				closePicker();
				if (customSelect) {
					customSelect(customValue);
				}
				return;
			}
			var target = event.target.closest("[data-action]");
			if (!target) {
				return;
			}
			var action = target.dataset.action;
			if (!action) {
				return;
			}
			event.preventDefault();
			var id = target.dataset.id;
			switch (action) {
				case "new-instance":
					openInstanceModal(target.dataset.version || "");
					break;
				case "open-mods":
					openModsModal(id);
					break;
				case "edit-instance":
					var instance = instanceById(id);
					if (instance) {
						navigate("/instances/" + encodeURIComponent(instance.id) + "/edit");
					}
					break;
				case "delete-instance":
					var doomed = instanceById(id);
					if (doomed) {
						openDeleteModal(doomed);
					}
					break;
				case "launch":
					startLaunch(id).catch(function (error) { toast(error.message, "error"); });
					break;
				case "stop":
					stopInstance(id).catch(function (error) { toast(error.message, "error"); });
					break;
				case "cancel-job":
					api("/api/jobs/" + encodeURIComponent(id) + "/cancel", { method: "POST" }).then(function () {
						toast("Task cancelled", "success");
					}).catch(function (error) { toast(error.message, "error"); });
					break;
				case "refresh-state":
					refreshState().then(function () {
						render();
						toast("State refreshed", "success");
					}).catch(function (error) { toast(error.message, "error"); });
					break;
				case "refresh-versions":
					state.versions = null;
					state.versionsError = "";
					render();
					break;
				case "close-picker":
					closePicker();
					break;
				case "pick-mod-provider":
					var providerTarget = target.closest("[data-mods]");
					openSelectPopover(target, [
						{ value: "modrinth", label: "Modrinth" },
						{ value: "curseforge", label: "CurseForge" }
					], state.modProvider, function (value) {
						state.modProvider = value;
						if (providerTarget) {
							searchMods(providerTarget.dataset.mods, 0);
						}
					});
					break;
				case "search-mods":
					searchMods(id, 0);
					break;
				case "install-mod":
					var installButton = target;
					installButton.disabled = true;
					var modsSection = target.closest("[data-mods]");
					var modInstanceID = modsSection ? modsSection.dataset.mods : state.active.id;
					api("/api/instances/" + encodeURIComponent(modInstanceID) + "/mods", {
						method: "POST",
						body: { provider: target.dataset.provider || state.modProvider, project_id: id }
					}).then(function (data) {
						if (data && data.job) {
							state.jobs.set(data.job.id, data.job);
							renderTransfers();
						}
						toast("Install started", "success");
						installButton.disabled = false;
					}).catch(function (error) {
						toast(error.message, "error");
						installButton.disabled = false;
					});
					break;
				case "mod-menu":
					var menuInstance = target.dataset.id;
					var menuFilename = target.dataset.filename;
					var menuEnabled = target.dataset.enabled === "1";
					openSelectPopover(target, [
						{ value: "check-update", label: "Check update" },
						{ value: "toggle", label: menuEnabled ? "Disable" : "Enable" },
						{ value: "delete", label: "Delete mod", danger: true }
					], "", function (value) {
						if (value === "check-update") {
							target.disabled = true;
							loadModUpdates(menuInstance, true).then(function (updates) {
								target.disabled = false;
								var entry = state.modUpdates.get(menuInstance);
								if (entry && entry.error) {
									toast(entry.error, "error");
									return;
								}
								var update = updates.find(function (item) {
									return item.filename === menuFilename;
								});
								openModUpdateModal(menuInstance, update ? [update] : []);
							});
						} else if (value === "toggle") {
							toggleMod(menuInstance, menuFilename, !menuEnabled);
						} else if (value === "delete") {
							openDeleteModsModal(menuInstance, [menuFilename]);
						}
					});
					break;
				case "check-mod-updates":
					var updateInstance = target.dataset.id;
					target.disabled = true;
					loadModUpdates(updateInstance, true).then(function (updates) {
						target.disabled = false;
						var entry = state.modUpdates.get(updateInstance);
						if (entry && entry.error) {
							toast(entry.error, "error");
							return;
						}
						openModUpdateModal(updateInstance, updates);
					});
					break;
				case "bulk-mod":
					bulkModAction(target.dataset.op);
					break;
				case "edit-data-dir":
					openDataDirModal();
					break;
				case "use-default-data-dir":
					var defaultInput = $("#data-dir-input");
					if (defaultInput) {
						defaultInput.value = state.data.default_data_dir || "";
					}
					break;
				case "open-instance-dir":
					target.disabled = true;
					api("/api/instances/" + encodeURIComponent(target.dataset.id) + "/open", { method: "POST" }).then(function () {
						toast("Folder opened", "success");
					}).catch(function (error) {
						toast(error.message, "error");
					}).finally(function () {
						target.disabled = false;
					});
					break;
				case "mod-page":
					var pageMods = target.closest("[data-mods]");
					if (pageMods) {
						searchMods(pageMods.dataset.mods, Number(target.dataset.offset) || 0);
					}
					break;
				case "pick-language":
					openPicker({
						title: "Select language",
						searchable: false,
						options: [
							{ value: "en", label: "English" },
							{ value: "zh-CN", label: "中文" }
						],
						selected: i18n.lang,
						onSelect: function (value) {
							i18n.setLang(value);
						}
					});
					break;
				case "close-modal":
					closeModal();
					break;
				case "add-offline":
					openOfflineModal();
					break;
				case "microsoft-login":
					openMicrosoftModal();
					break;
				case "account-default":
					api("/api/accounts/" + encodeURIComponent(id) + "/default", { method: "POST" }).then(function () {
						toast("Default account changed", "success");
						return refreshState().then(render);
					}).catch(function (error) { toast(error.message, "error"); });
					break;
				case "account-delete":
					var account = accountById(id);
					if (account) {
						openModal("Remove account", '' +
							'<form id="account-delete-form" data-id="' + attr(account.id) + '">' +
								'<p style="margin-top:0">' + escapeHTML(t("Remove {name} from this launcher? The local game files are not touched.", { name: account.name })) + "</p>" +
								'<p class="form-error" hidden></p>' +
								'<div class="form-actions"><button class="btn" type="button" data-action="close-modal">Cancel</button><button class="btn btn-danger" type="submit">Remove account</button></div>' +
							"</form>");
					}
					break;
				case "use-java":
					var javaPath = target.dataset.path || "";
					setPickerValue("java_path", javaPath, javaPath || "Auto-detect", false);
					toast("Java path selected; save settings to apply", "success");
					break;
				case "console-top":
					var topConsole = document.querySelector("[data-log]");
					if (topConsole) {
						topConsole.scrollTop = 0;
					}
					break;
				case "console-bottom":
					var bottomConsole = document.querySelector("[data-log]");
					if (bottomConsole) {
						bottomConsole.scrollTop = bottomConsole.scrollHeight;
					}
					break;
				case "clear-console":
					var clearConsole = document.querySelector("[data-log]");
					if (clearConsole) {
						state.logs.set(clearConsole.dataset.log, []);
						renderConsole(clearConsole.dataset.log, false);
					}
					break;
				default:
					break;
			}
		});

		document.addEventListener("submit", function (event) {
			var form = event.target;
			if (!form.id) {
				return;
			}
			event.preventDefault();
			switch (form.id) {
				case "instance-form":
					handleInstanceSubmit(form);
					break;
				case "settings-form":
					handleSettingsSubmit(form);
					break;
				case "offline-form":
					handleOfflineSubmit(form);
					break;
				case "microsoft-form":
					handleMicrosoftSubmit(form);
					break;
				case "delete-instance-form":
					handleDeleteInstance(form);
					break;
				case "account-delete-form":
					handleAccountDelete(form);
					break;
				case "mod-delete-form":
					handleDeleteMod(form);
					break;
				case "data-dir-form":
					handleDataDir(form);
					break;
				case "mod-update-form":
					handleModUpdateSubmit(form);
					break;
			}
		});

		document.addEventListener("input", function (event) {
			var target = event.target;
			if (target.id === "mod-search") {
				state.modQuery = target.value;
				return;
			}
			if (target.id === "console-search") {
				state.consoleQuery = target.value;
				state.consoleMatchIndex = 0;
				var consoleElement = document.querySelector("[data-log]");
				if (consoleElement) {
					renderConsole(consoleElement.dataset.log, true);
				}
				return;
			}
			if (target.id === "picker-search") {
				if (state.picker) {
					state.picker.query = target.value;
					renderPicker();
				}
				return;
			}
			if (target.id === "field-name") {
				var form = $("#instance-form");
				if (form && form.dataset.mode === "create") {
					form.dataset.nameEdited = "1";
				}
			}
			if (target.id === "version-search") {
				state.versionQuery = target.value;
				filterVersions();
			}
		});

		document.addEventListener("change", function (event) {
			var target = event.target;
			if (target.matches("[data-mod-select]")) {
				if (target.checked) {
					state.modSelected.add(modSelectionKey(target.dataset.id, target.dataset.filename));
				} else {
					state.modSelected.delete(modSelectionKey(target.dataset.id, target.dataset.filename));
				}
				updateModToolbar(target.dataset.id);
				return;
			}
			if (target.matches("[data-mod-select-all]")) {
				var allMods = state.installedMods.get(target.dataset.id) || [];
				allMods.forEach(function (mod) {
					var key = modSelectionKey(target.dataset.id, mod.filename);
					if (target.checked) {
						state.modSelected.add(key);
					} else {
						state.modSelected.delete(key);
					}
				});
				$$("[data-mod-select]").forEach(function (box) {
					box.checked = target.checked;
				});
				updateModToolbar(target.dataset.id);
				return;
			}
			if (target.id === "version-all") {
				state.versionsAll = target.checked;
				state.versions = null;
				state.versionsError = "";
				render();
				return;
			}
		});

		document.addEventListener("keydown", function (event) {
			if (event.key === "Enter" && event.target.id === "console-search") {
				event.preventDefault();
				var marks = $$("[data-log] mark");
				if (marks.length) {
					var mark = marks[state.consoleMatchIndex % marks.length];
					state.consoleMatchIndex += 1;
					mark.scrollIntoView({ block: "center" });
				}
				return;
			}
			if (event.key === "Enter" && event.target.id === "mod-search") {
				event.preventDefault();
				var modsSection = event.target.closest("[data-mods]");
				if (modsSection) {
					searchMods(modsSection.dataset.mods, 0);
				}
				return;
			}
			if (event.key === "Enter" && event.target.id === "picker-custom-input" && state.picker) {
				event.preventDefault();
				var customValue = event.target.value.trim();
				if (customValue && state.picker.onSelect) {
					var customSelect = state.picker.onSelect;
					closePicker();
					customSelect(customValue);
				}
				return;
			}
			if (event.key !== "Escape") {
				return;
			}
			if (state.selectPopover) {
				closeSelectPopover();
				return;
			}
			if (!$("#picker-backdrop").hidden) {
				closePicker();
				return;
			}
			if (!$("#modal-backdrop").hidden) {
				closeModal();
			}
		});

		$("#theme-btn").addEventListener("click", function () {
			window.amclTheme.toggle();
		});
		$("#menu-btn").addEventListener("click", function () {
			toggleSidebar();
		});
		$("#sidebar-backdrop").addEventListener("click", function () {
			toggleSidebar(false);
		});
		$("#modal-backdrop").addEventListener("click", function (event) {
			if (event.target === $("#modal-backdrop")) {
				closeModal();
			}
		});
		$("#picker-backdrop").addEventListener("click", function (event) {
			if (event.target === $("#picker-backdrop")) {
				closePicker();
			}
		});
		document.addEventListener("amcl:lang", function () {
			updateLangButton();
			if (state.data) {
				setNav();
				render();
			} else {
				i18n.apply(document.body);
			}
			var backdrop = $("#modal-backdrop");
			if (backdrop && !backdrop.hidden) {
				i18n.apply(backdrop);
			}
			if (state.picker) {
				renderPicker();
			}
		});
		window.addEventListener("hashchange", route);
		window.addEventListener("resize", function () {
			if (state.selectPopover) {
				closeSelectPopover();
			}
			if (window.innerWidth > 960) {
				toggleSidebar(false);
			}
		});
		window.addEventListener("scroll", function () {
			if (state.selectPopover) {
				closeSelectPopover();
			}
		}, { passive: true });
		window.addEventListener("unhandledrejection", function (event) {
			if (event.reason && event.reason.message) {
				toast(event.reason.message, "error");
			}
		});
	}

	function filterVersions() {
		var versions = filterItems(state.versions || [], state.versionQuery, ["id", "type"]);
		var rows = $("#version-rows");
		if (rows) {
			rows.innerHTML = versionRowsHTML(versions.slice(0, 500));
			i18n.apply(rows);
		}
		var label = $("#version-count");
		if (label) {
			label.textContent = t("{n} versions", { n: versions.length });
		}
	}

	function toggleSidebar(force) {
		var open = typeof force === "boolean" ? force : !document.body.classList.contains("sidebar-open");
		document.body.classList.toggle("sidebar-open", open);
		var button = $("#menu-btn");
		if (button) {
			button.setAttribute("aria-expanded", open ? "true" : "false");
		}
		var backdrop = $("#sidebar-backdrop");
		if (backdrop) {
			backdrop.hidden = !open;
		}
	}

	/* ---------------------------------------------------------------------
	 * boot
	 * ------------------------------------------------------------------- */

	function revealApp() {
		document.documentElement.classList.add("is-ready");
	}

	function boot() {
		wire();
		updateLangButton();
		refreshState().then(function () {
			route();
			i18n.apply(document.body);
			connectEvents();
			revealApp();
		}).catch(function (error) {
			$("#view").innerHTML = '<div class="empty" style="margin-top:12vh"><h2>Could not reach the launcher</h2><p>' + escapeHTML(error.message) + '</p><div class="btn-line"><button class="btn btn-primary" type="button" data-action="refresh-state">Retry</button></div></div>';
			i18n.apply(document.body);
			setLive(false);
			revealApp();
		});
		window.setInterval(function () {
			if (!state.live) {
				refreshState().then(function () {
					if (state.active.name !== "versions") {
						render();
					}
				}).catch(function () { });
			}
		}, 15000);
	}

	boot();
})();
