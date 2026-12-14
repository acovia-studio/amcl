var i18n = window.amclI18n || {
		conv: function (value) { return value; },
		applyStatic: function () { },
		lang: "en"
	};
	var i18conv = i18n.conv;
var DEFAULTS = { width: 960, height: 540 };
	var LOADERS = ["vanilla", "fabric", "quilt", "forge", "neoforge"];
	var MIRRORS = [
		{ value: "mojang", key: "ui.mojang_official" },
		{ value: "bmclapi", key: "ui.bmclapi_china_mirror" }
	];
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
var PICKER_CHEVRON = '<svg class="picker-caret" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>';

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
		var settings = Object.assign({}, options || {});
		settings.headers = Object.assign({}, settings.headers || {});
		if (settings.body instanceof FormData) {
			delete settings.headers["Content-Type"];
		} else {
			settings.headers["Content-Type"] = "application/json";
			if (settings.body && typeof settings.body !== "string") {
				settings.body = JSON.stringify(settings.body);
			}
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
			return i18conv("ui.never");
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

	function memoryShort(instance) {
		return instance.memory_mb > 0 ? instance.memory_mb + " MiB" : i18conv("ui.auto");
	}


	function countLabel(value, unitKey) {
		return value + " " + i18conv(unitKey);
	}

	function pageLabel(page, pages) {
		return (i18conv("ui.page_prefix") + " " + page + " / " + pages + " " + i18conv("ui.page_suffix")).trim();
	}

	function defaultLabel(value) {
		return i18conv("ui.default") + i18conv("ui.colon") + " " + value;
	}

	function errorLabel(key, message) {
		return i18conv(key) + i18conv("ui.colon") + " " + message;
	}

	function selectLabel(value) {
		return i18conv("ui.select") + " " + value;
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
		var job = latestJobFor(instance.name);
		return Boolean(job && job.kind === "launch" && (job.status === "running" || job.status === "queued"));
	}

	function instanceByName(name) {
		if (!state.data) {
			return null;
		}
		var needle = String(name || "").toLowerCase();
		return state.data.instances.find(function (instance) {
			return instance.name.toLowerCase() === needle;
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

	function latestJobFor(instanceName) {
		var jobs = sortedJobs().filter(function (job) {
			return job.instance_name === instanceName;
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
		var keys = {
			running: "ui.running_2",
			queued: "ui.queued",
			succeeded: "ui.done",
			failed: "ui.failed",
			cancelled: "ui.cancelled",
			stopped: "ui.stopped"
		};
		return i18conv(keys[status] || "ui.unknown");
	}

	function runningBadge(instance) {
		return isRunning(instance) ? '<span class="badge badge-success">' + i18conv("ui.running_2") + '</span>' : "";
	}

	function jobLabel(kind) {
		var keys = {
			install: "ui.install",
			mod: "ui.mod",
			"mod-update": "ui.update",
			modpack: "ui.modpack",
			launch: "ui.launch",
			login: "ui.sign_in"
		};
		return i18conv(keys[kind] || "ui.task");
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
			cancel = '<button class="btn btn-sm" type="button" data-action="cancel-job" data-id="' + attr(job.id) + '">' + ICONS.cancel + i18conv("ui.cancel") + "</button>";
		}
		var empty = i18conv(job ? "ui.loading_output" : "ui.no_console_output_yet_install_or_launch_the_instance_to_see_logs");
		return '<div class="console-card">' +
			'<div class="console-head">' +
				'<span class="console-title"><span class="live-dot"></span>' + i18conv("ui.console") + status + "</span>" +
				'<div class="console-tools">' +
					'<button class="btn btn-sm" type="button" data-action="console-top">' + i18conv("ui.top") + '</button>' +
					'<button class="btn btn-sm" type="button" data-action="console-bottom">' + i18conv("ui.bottom") + '</button>' +
					'<button class="btn btn-sm" type="button" data-action="clear-console">' + i18conv("ui.clear") + '</button>' +
					cancel +
				"</div>" +
			"</div>" +
			'<div class="console" data-log="' + attr(jobID) + '" >' + consoleEmptyHTML(empty) + "</div>" +
			'<div class="console-footer">' +
				'<label class="console-search">' +
					'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><circle cx="11" cy="11" r="6.5"/><path d="m16 16 4 4"/></svg>' +
					'<input id="console-search" type="search" placeholder="' + i18conv("ui.search_output") + '" value="' + attr(state.consoleQuery) + '">' +
				"</label>" +
				'<span class="console-match-count" id="console-match-count"></span>' +
			"</div>" +
		"</div>";
	}

	function progressParts(job, includeBytes) {
		var progress = job && job.progress ? job.progress : {};
		var parts = [];
		if (progress.files_total) {
			parts.push(progress.files_done + "/" + progress.files_total + " " + i18conv("ui.files_unit"));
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
			return (job.kind === "install" || job.kind === "mod" || job.kind === "mod-update" || job.kind === "modpack") && (job.status === "running" || job.status === "queued");
		});
		dock.hidden = !jobs.length;
		document.body.classList.toggle("has-transfers", jobs.length > 0);
		if (!jobs.length) {
			dock.replaceChildren();
			return;
		}
		dock.innerHTML = '<p class="transfer-dock-title">' + escapeHTML(i18conv("ui.downloads")) + "</p>" + jobs.map(function (job) {
			var percent = progressPercent(job);
			return '<a class="transfer" href="#/jobs/' + attr(job.id) + '">' +
				'<div class="transfer-head"><span class="transfer-name">' + escapeHTML(jobLabel(job.kind)) + " · " + escapeHTML(job.target || "") + "</span>" +
					'<span class="transfer-percent">' + percent.toFixed(0) + "%</span></div>" +
				'<p class="transfer-stage">' + escapeHTML(job.message || job.stage || job.status) + "</p>" +
				'<div class="transfer-track"><div class="transfer-fill" style="width:' + percent.toFixed(1) + '%"></div></div>' +
				'<span class="transfer-meta">' + escapeHTML(progressText(job)) + "</span>" +
			"</a>";
		}).join("");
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
			return i18conv("ui.vanilla");
		}
		return loaderName(loader) + (instance.loader_version ? " " + instance.loader_version : "");
	}

	function loaderTypeLabel(loader) {
		return loader === "vanilla" ? i18conv("ui.vanilla") : loaderName(loader);
	}

	function mirrorLabel(value) {
		var match = MIRRORS.find(function (item) { return item.value === value; });
		return i18conv((match || MIRRORS[0]).key);
	}

	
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
		}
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

	function notFound(title, text, href, label) {
		return '<div class="empty" style="margin-top:12vh"><h2>' + escapeHTML(title) + "</h2><p>" + escapeHTML(text) + '</p><div class="btn-line"><a class="btn btn-primary" href="' + attr(href) + '">' + escapeHTML(label) + "</a></div></div>";
	}

	function providerLabel(value) {
		return value === "curseforge" ? "CurseForge" : "Modrinth";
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

	function isTerminal(status) {
		return status === "succeeded" || status === "failed" || status === "cancelled";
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
			state.logs.set(jobID, [errorLabel("ui.could_not_load_console_output", error.message)]);
			return state.logs.get(jobID);
		});
	}

	function renderConsole(jobID, focusMatch) {
		var element = document.querySelector('[data-log="' + cssEscape(jobID) + '"]');
		if (!element) {
			return;
		}
		var lines = state.logs.get(jobID) || [];
		if (!lines.length) {
			element.innerHTML = consoleEmptyHTML(i18conv("ui.no_console_output_was_recorded"));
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

	function openModal(title, body) {
		var titleElement = $("#modal-title");
		titleElement.textContent = title;
		$("#modal-body").innerHTML = body;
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

	function openPicker(config) {
		state.picker = Object.assign({ query: "", options: [], searchable: true }, config);
		$("#picker-search").value = "";
		$("#picker-search-wrap").hidden = config.searchable === false;
		$("#picker-custom-input").value = "";
		$("#picker-custom-input").placeholder = config.customPlaceholder || i18conv("ui.custom_value");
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
		$("#picker-title").textContent = state.picker.title || "";
		$("#picker-search").placeholder = state.picker.search || i18conv("ui.search");
		$("#picker-custom-input").placeholder = state.picker.customPlaceholder || i18conv("ui.custom_value");
		var options = filterItems(state.picker.options, state.picker.query, ["label", "type", "date", "meta"]);
		var selected = state.picker.selected;
		$("#picker-list").innerHTML = (options.map(function (item) {
			var meta = "";
			if (item.type) {
				meta = item.date || "";
			} else if (item.meta) {
				meta = item.meta;
			}
			var badge = "";
			if (item.type) {
				var badgeClass = item.type === "release" ? "badge-success" : (item.type === "snapshot" ? "badge-warning" : "badge-muted");
				badge = '<span class="badge ' + badgeClass + '">' + escapeHTML(i18conv("ui." + item.type)) + "</span>";
			} else if (item.stable !== undefined) {
				badge = '<span class="badge ' + (item.stable ? "badge-success" : "badge-warning") + '">' + escapeHTML(i18conv(item.stable ? "ui.stable" : "ui.unstable")) + "</span>";
			}
			return '<button class="picker-option' + (item.value === selected ? " selected" : "") + '" type="button" role="option" aria-selected="' + (item.value === selected ? "true" : "false") + '" data-picker-option="' + attr(item.value) + '">' +
				'<span class="picker-option-main"><strong>' + escapeHTML(item.label) + "</strong>" + (meta ? "<small>" + escapeHTML(meta) + "</small>" : "") + "</span>" + badge +
			"</button>";
		}).join(""));
		$("#picker-empty").hidden = options.length > 0;
		$("#picker-empty").textContent = i18conv("ui.no_results");
	}

	function openSelectPopover(anchor, options, selected, onSelect) {
		var popover = $("#select-popover");
		state.selectPopover = { onSelect: onSelect };
		popover.innerHTML = (options.map(function (item) {
			return '<button class="select-option' + (item.value === selected ? " selected" : "") + (item.danger ? " danger" : "") + '" type="button" data-select-value="' + attr(item.value) + '">' + escapeHTML(item.label) + "</button>";
		}).join(""));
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

	function closeSelectPopover() {
		state.selectPopover = null;
		$("#select-popover").hidden = true;
		$("#select-popover").replaceChildren();
	}

	function showFormError(form, message) {
		var element = form.querySelector(".form-error");
		if (!element) {
			toast(message, "error");
			return;
		}
		element.textContent = message;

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

export { $, $$, DEFAULTS, ICONS, LOADERS, MIRRORS, PICKER_CHEVRON, accountById, api, appendLog, attr, closeModal, closePicker, closeSelectPopover, consoleEmptyHTML, consoleHTML, countLabel, cssEscape, defaultLabel, detailCell, errorLabel, escapeHTML, fetchLoaderVersions, filterItems, formatBytes, formatCount, formatDate, formatTime, highlightSearch, hydrateConsole, i18conv, i18n, initial, instanceByName, isInstalled, isRunning, isTerminal, jobLabel, latestJobFor, linkedSentence, loadJobLog, loadVersions, loaderLabel, loaderName, loaderTypeLabel, matchesSearch, memoryShort, mirrorLabel, notFound, openModal, pageLabel, openPicker, openSelectPopover, pad2, pickerField, progressHTML, progressParts, progressPercent, progressText, providerLabel, renderConsole, renderPicker, renderTransfers, runningBadge, selectLabel, setFormBusy, setPickerValue, showFormError, sortedJobs, state, statusBadge, statusLabel, toast, updateConsoleCount };
