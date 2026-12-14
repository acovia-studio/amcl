import { $, $$, countLabel, defaultLabel, errorLabel, pageLabel, selectLabel, DEFAULTS, ICONS, accountById, api, attr, consoleHTML, detailCell, escapeHTML, notFound, fetchLoaderVersions, filterItems, formatDate, formatTime, hydrateConsole, i18n, initial, instanceByName, isInstalled, isRunning, jobLabel, latestJobFor, linkedSentence, loadVersions, loaderLabel, loaderName, loaderTypeLabel, memoryShort, mirrorLabel, pickerField, progressHTML, progressText, renderTransfers, runningBadge, setPickerValue, sortedJobs, state, statusBadge, i18conv } from "./core.js";
import { loadInstalledMods, loadModUpdates, viewInstanceMods } from "./mods.js";

	function jobTable(jobs) {
		if (!jobs.length) {
			return '<div class="empty"><h2>' + i18conv("ui.no_activity_yet") + '</h2><p>' + i18conv("ui.installs_launches_and_sign_ins_will_appear_here") + '</p></div>';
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
		return '<div class="table-wrap"><table class="data"><thead><tr><th>' + i18conv("ui.status") + '</th><th>' + i18conv("ui.task") + '</th><th>' + i18conv("ui.target") + '</th><th>' + i18conv("ui.started") + '</th><th>' + i18conv("ui.progress") + '</th></tr></thead><tbody>' + rows + "</tbody></table></div>";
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
					return { name: "edit", key: parts[1] };
				}
				if (parts[1] && parts[2] === "mods") {
					return { name: "mods", key: parts[1] };
				}
				if (parts[1]) {
					return { name: "instance", key: parts[1] };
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
					return { name: "job", key: parts[1] };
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
		return state.active.name + (state.active.key ? ":" + state.active.key : "");
	}

	function updateLangButton() {
		var value = $("#lang-value");
		if (value) {
			value.textContent = i18n.lang === "zh-CN" ? "中文" : (i18n.lang === "zh-TW" ? "繁中" : "EN");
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
		document.title = i18conv(pageTitle(name)) + " · " + i18conv("ui.acovia_mc_launcher");
	}

	function pageTitle(name) {
		switch (name) {
			case "instances": return "ui.instances";
			case "instance": return "ui.instance";
			case "edit": return "ui.general";
			case "mods": return "ui.mods";
			case "versions": return "ui.versions";
			case "accounts": return "ui.accounts";
			case "settings": return "ui.settings";
			case "tasks": return "ui.tasks";
			case "job": return "ui.task";
			default: return "ui.overview";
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
				html = viewInstance(state.active.key);
				break;
			case "edit":
				html = viewEdit(state.active.key);
				break;
			case "mods":
				html = viewInstanceMods(state.active.key);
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
				html = viewJob(state.active.key);
				break;
			default:
				html = viewOverview();
		}
		if (state.active.name === "mods" && state.modSelectionInstance !== state.active.key) {
			state.modSelected.clear();
			state.modSelectionInstance = state.active.key;
		} else if (state.active.name !== "mods") {
			state.modSelected.clear();
		}
		view.innerHTML = html;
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
			var instance = instanceByName(state.active.key);
			$("#sidebar-edit").innerHTML = editSidebarHTML(instance, state.active.name);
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
			container.innerHTML = '<li><span class="sidebar-muted">' + i18conv("ui.no_instances_yet") + '</span></li>';
			return;
		}
		var activeID = state.active.name === "instance" ? state.active.key : "";
		container.innerHTML = (state.data.instances.map(function (instance) {
			var active = instance.name === activeID ? " active" : "";
			return '<li><a class="sidebar-link' + active + '" data-instance-id="' + attr(instance.name) + '" href="#/instances/' + encodeURIComponent(instance.name) + '">' +
				'<span class="instance-dot' + (isRunning(instance) ? " running" : "") + '"></span>' +
				"<span>" + escapeHTML(instance.name) + "</span>" +
				"</a></li>";
		}).join(""));
	}

	function editSidebarHTML(instance, page) {
		if (!instance) {
			return "";
		}
		function link(label, target, active) {
			return '<li><a class="sidebar-link' + (active ? " active" : "") + '" href="#/instances/' + encodeURIComponent(instance.name) + "/" + target + '"><span>' + escapeHTML(label) + "</span></a></li>";
		}
		return '<a class="sidebar-link sidebar-back" href="#/instances/' + encodeURIComponent(instance.name) + '"><span>←</span><span>' + i18conv("ui.back_to_instance") + '</span></a>' +
			'<p class="sidebar-heading">' + i18conv("ui.instance_settings") + '</p><ul class="sidebar-list">' +
			link(i18conv("ui.general"), "edit", page === "edit") +
			link(i18conv("ui.mods"), "mods", page === "mods") +
			'</ul><button class="sidebar-link sidebar-folder" type="button" data-action="open-instance-dir" data-id="' + attr(instance.name) + '"><span>' + i18conv("ui.open_folder") + '</span><span class="sidebar-arrow">' + ICONS.external + "</span></button>";
	}

	function updateSidebarActive() {
		var activeID = state.active.name === "instance" ? state.active.key : "";
		$$("#sidebar-instances .sidebar-link").forEach(function (link) {
			link.classList.toggle("active", link.dataset.instanceId === activeID);
		});
	}

	function afterRender() {
		if (state.active.name === "instance") {
			var instance = instanceByName(state.active.key);
			var job = instance ? latestJobFor(instance.name) : null;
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
			var modInstance = instanceByName(state.active.key);
			if (modInstance) {
				if (!state.installedMods.has(modInstance.name)) {
					loadInstalledMods(modInstance.name);
				}
				if (!state.modUpdates.has(modInstance.name)) {
					loadModUpdates(modInstance.name, false);
				}
			}
		}
		if (state.active.name === "job") {
			hydrateConsole(state.active.key);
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
					'<p class="eyebrow">' + i18conv("ui.acovia_minecraft_launcher") + '</p>' +
					"<h1>" + i18conv("ui.overview") + "</h1>" +
					'<p class="lead">' + i18conv("ui.keep_instances_ready_install_versions_and_launch_minecraft_java_edition_from_one_local_console") + '</p>' +
				"</div>" +
				'<div class="head-actions">' +
					'<button class="btn btn-primary" type="button" data-action="new-instance">' + ICONS.plus + i18conv("ui.new_instance") + "</button>" +
				"</div>" +
			"</header>" +
			'<section class="stat-grid">' +
				statCard(i18conv("ui.instances"), instances.length, countLabel(ready, "ui.ready_unit")) +
				statCard(i18conv("ui.running"), running, running ? i18conv("ui.game_processes") : i18conv("ui.nothing_running")) +
				statCard(i18conv("ui.java"), state.data.javas.length, state.data.javas.length ? countLabel(state.data.javas.length, "ui.installations_detected") : i18conv("ui.set_a_java_path")) +
				statCard(i18conv("ui.accounts"), state.data.accounts.length, accountsNote()) +
			"</section>" +
			'<section class="section">' +
				'<div class="section-head"><h2>' + i18conv("ui.quick_launch") + '</h2><a href="#/instances">' + i18conv("ui.all_instances") + '</a></div>' +
				(quick.length ? '<div class="instance-grid">' + quick.map(instanceCard).join("") + "</div>" : emptyInstances()) +
			"</section>" +
			'<section class="section">' +
				'<div class="section-head"><h2>' + i18conv("ui.recent_activity") + '</h2>' + (jobs.length ? '<a href="#/jobs/' + attr(jobs[0].id) + '">' + i18conv("ui.latest_job") + '</a>' : "") + "</div>" +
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
			: '<div class="empty"><h2>' + escapeHTML(i18conv("ui.no_tasks_are_running")) + '</h2><p>' + escapeHTML(i18conv("ui.installs_downloads_and_sign_ins_appear_here_while_they_are_running")) + "</p></div>";
		return '' +
			'<header class="page-head"><div><p class="eyebrow">' + escapeHTML(i18conv("ui.activity")) + '</p><h1>' + escapeHTML(i18conv("ui.tasks")) + '</h1>' +
				'<p class="lead">' + escapeHTML(i18conv("ui.running_and_recent_installs_downloads_and_sign_ins")) + "</p></div></header>" +
			'<section class="section"><div class="section-head"><h2>' + escapeHTML(i18conv("ui.ongoing")) + '</h2><span class="muted mono">' + escapeHTML(countLabel(active.length, "ui.active_unit")) + "</span></div>" + activeHTML + "</section>" +
			'<section class="section"><div class="section-head"><h2>' + escapeHTML(i18conv("ui.recent")) + '</h2></div>' + jobTable(recent) + "</section>";
	}

	function accountsNote() {
		if (!state.data.accounts.length) {
			return i18conv("ui.add_an_offline_account");
		}
		var selected = state.data.accounts.find(function (account) { return account.default; });
		return selected ? defaultLabel(selected.name) : i18conv("ui.no_default_account");
	}

	function statCard(label, value, note) {
		return '<div class="stat-card"><p class="stat-label">' + escapeHTML(label) + '</p><p class="stat-value">' + escapeHTML(value) + '</p><p class="stat-note">' + escapeHTML(note) + "</p></div>";
	}

	function emptyInstances() {
		return '<div class="empty"><h2>' + i18conv("ui.no_instances_yet") + '</h2><p>' + i18conv("ui.create_an_instance_pick_a_minecraft_version_and_install_it_the_launcher_downloads_the_client_libraries_and_assets_for_you") + '</p><div class="btn-line"><button class="btn" type="button" data-action="import-modpack">' + ICONS.external + i18conv("ui.import_modpack") + '</button><button class="btn btn-primary" type="button" data-action="new-instance">' + ICONS.plus + i18conv("ui.create_instance") + '</button></div></div>';
	}

	function instanceCard(instance) {
		return '<article class="instance-card">' +
			'<div class="instance-card-head">' +
				'<div class="instance-icon">' + escapeHTML(initial(instance.name)) + "</div>" +
				'<div class="instance-title"><h3><a href="#/instances/' + encodeURIComponent(instance.name) + '" style="color:inherit;text-decoration:none">' + escapeHTML(instance.name) + "</a></h3><p>" + escapeHTML(instance.version) + " · " + escapeHTML(loaderLabel(instance)) + "</p></div>" +
			"</div>" +
			'<div class="instance-card-meta">' + runningBadge(instance) +
				'<span class="badge badge-muted">' + escapeHTML(memoryShort(instance)) + "</span>" +
				(instance.server ? '<span class="badge badge-muted">' + escapeHTML(instance.server) + "</span>" : "") +
			"</div>" +
			'<div class="instance-card-actions">' + runButton(instance, true) + consoleLink(instance, true) + "</div>" +
		"</article>";
	}

	function runButton(instance, small) {
		var size = small ? " btn-sm" : "";
		if (isRunning(instance)) {
			return '<button class="btn btn-danger' + size + '" type="button" data-action="stop" data-id="' + attr(instance.name) + '">' + ICONS.stop + i18conv("ui.stop") + "</button>";
		}
		return '<button class="btn btn-primary' + size + '" type="button" data-action="launch" data-id="' + attr(instance.name) + '">' + ICONS.play + i18conv("ui.launch") + "</button>";
	}

	function consoleLink(instance, small) {
		return '<a class="btn' + (small ? " btn-sm" : "") + '" href="#/instances/' + encodeURIComponent(instance.name) + '">' + ICONS.console + i18conv("ui.console") + "</a>";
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
							"<h3><a href=\"#/instances/" + encodeURIComponent(instance.name) + "\">" + escapeHTML(instance.name) + "</a></h3>" +
							"<p>" + escapeHTML(instance.version) + " · " + escapeHTML(loaderLabel(instance)) + " · " + escapeHTML(memoryShort(instance)) + "</p>" +
						"</div>" +
					"</div>" +
					'<div class="instance-row-actions">' + runningBadge(instance) + runButton(instance, true) + consoleLink(instance, true) +
						'<button class="btn btn-sm" type="button" data-action="edit-instance" data-id="' + attr(instance.name) + '">' + ICONS.edit + i18conv("ui.edit") + "</button>" +
						'<button class="btn btn-ghost btn-sm" type="button" data-action="delete-instance" data-id="' + attr(instance.name) + '">' + ICONS.trash + i18conv("ui.delete") + "</button>" +
					"</div>" +
				"</div>";
			}).join("") + "</div>";
		} else {
			body = emptyInstances();
		}
		return '' +
			'<header class="page-head">' +
				"<div><p class=\"eyebrow\">" + i18conv("ui.library") + "</p><h1>" + i18conv("ui.instances") + "</h1><p class=\"lead\">" + i18conv("ui.each_instance_has_its_own_game_directory_account_java_runtime_and_memory_settings") + "</p></div>" +
				'<div class="head-actions"><button class="btn" type="button" data-action="import-modpack">' + ICONS.external + i18conv("ui.import_modpack") + '</button><button class="btn btn-primary" type="button" data-action="new-instance">' + ICONS.plus + i18conv("ui.new_instance") + '</button></div>' +
			"</header>" + body;
	}

	function viewInstance(id) {
		var instance = instanceByName(id);
		if (!instance) {
			return notFound(i18conv("ui.instance_not_found"), i18conv("ui.this_instance_does_not_exist_or_has_been_deleted"), "#/instances", i18conv("ui.back_to_instances"));
		}
		var job = latestJobFor(instance.name);
		var actions = runButton(instance, false);
		actions += '<button class="btn" type="button" data-action="edit-instance" data-id="' + attr(instance.name) + '">' + ICONS.edit + i18conv("ui.edit") + "</button>";
		actions += '<button class="btn btn-ghost" type="button" data-action="delete-instance" data-id="' + attr(instance.name) + '">' + ICONS.trash + i18conv("ui.delete") + "</button>";

		var account = accountById(instance.account_id);
		var accountLabel = account ? account.name : (state.data.default_account ? i18conv("ui.default_account") : i18conv("ui.not_set"));
		var javaLabel = instance.java_path || i18conv("ui.auto_detect");
		var jobID = job ? job.id : "";

		return '' +
			'<p class="breadcrumb"><a href="#/instances">' + i18conv("ui.instances") + '</a><span>/</span><span>' + escapeHTML(instance.name) + "</span></p>" +
			'<div class="detail-head">' +
				'<div class="detail-title"><div class="instance-icon">' + escapeHTML(initial(instance.name)) + "</div>" +
					"<div><h1>" + escapeHTML(instance.name) + "</h1>" +
						'<div class="detail-sub">' + runningBadge(instance) +
							'<span class="badge badge-accent">' + escapeHTML(instance.version) + "</span>" +
							'<span class="badge">' + escapeHTML(loaderLabel(instance)) + "</span>" +
							'<span class="badge badge-muted">' + escapeHTML(memoryShort(instance)) + "</span>" +
						"</div>" +
					"</div>" +
				"</div>" +
				'<div class="head-actions">' + actions + "</div>" +
			"</div>" +
			(job && (job.status === "running" || job.status === "queued") ? progressHTML(job) : "") +
			'<dl class="detail-grid">' +
				detailCell(i18conv("ui.minecraft"), instance.version) +
				detailCell(i18conv("ui.loader"), loaderLabel(instance)) +
				detailCell(i18conv("ui.account"), accountLabel) +
				detailCell(i18conv("ui.java"), javaLabel) +
			"</dl>" +
			'<p class="detail-path"><span>' + i18conv("ui.game_directory") + '</span><code>' + escapeHTML(instance.game_dir) + "</code></p>" +
			consoleHTML(job, true);
	}

	function viewVersions() {
		if (state.versions === null) {
			if (state.versionsError) {
				return '' +
					'<header class="page-head"><div><p class="eyebrow">' + i18conv("ui.mojang_manifest") + '</p><h1>' + i18conv("ui.versions") + '</h1></div></header>' +
					'<div class="empty"><h2>' + i18conv("ui.could_not_load_versions") + '</h2><p>' + escapeHTML(state.versionsError) + '</p><div class="btn-line"><button class="btn btn-primary" type="button" data-action="refresh-versions">' + ICONS.refresh + i18conv("ui.try_again") + "</button></div></div>";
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
			return '<header class="page-head"><div><p class="eyebrow">' + i18conv("ui.mojang_manifest") + '</p><h1>' + i18conv("ui.versions") + '</h1><p class="lead">' + i18conv("ui.loading_the_version_manifest") + '</p></div></header>';
		}

		var versions = filterItems(state.versions, state.versionQuery, ["id", "type"]);
		var rows = versionRowsHTML(versions.slice(0, 500));

		return '' +
			'<header class="page-head">' +
				"<div><p class=\"eyebrow\">" + i18conv("ui.mojang_manifest") + "</p><h1>" + i18conv("ui.versions") + "</h1><p class=\"lead\">" + i18conv("ui.choose_a_release_or_snapshot_and_turn_it_into_an_instance_with_the_loader_of_your_choice") + "</p></div>" +
				'<div class="head-actions"><button class="btn" type="button" data-action="refresh-versions">' + ICONS.refresh + i18conv("ui.refresh") + "</button></div>" +
			"</header>" +
			'<div class="row mb-16" style="justify-content:space-between">' +
				'<div class="row"><input id="version-search" type="search" placeholder="' + i18conv("ui.search_versions") + '" value="' + attr(state.versionQuery) + '" style="width:240px">' +
				'<label class="check"><input id="version-all" type="checkbox"' + (state.versionsAll ? " checked" : "") + '><span>' + i18conv("ui.show_snapshots_and_old_versions") + '</span></label></div>' +
				'<span class="muted mono" id="version-count">' + countLabel(versions.length, "ui.versions_unit") + "</span>" +
			"</div>" +
			'<div class="table-wrap"><table class="data"><thead><tr><th>' + i18conv("ui.version") + '</th><th>' + i18conv("ui.type") + '</th><th>' + i18conv("ui.released") + '</th><th></th></tr></thead><tbody id="version-rows">' + rows + "</tbody></table></div>";
	}

	function versionRowsHTML(versions) {
		return versions.map(function (version) {
			return "<tr>" +
				'<td class="mono"><strong>' + escapeHTML(version.id) + "</strong></td>" +
				"<td>" + versionTypeBadge(version.type) + "</td>" +
				'<td class="muted nowrap">' + escapeHTML(formatDate(version.release_time)) + "</td>" +
				'<td class="actions"><button class="btn btn-sm" type="button" data-action="new-instance" data-version="' + attr(version.id) + '">' + ICONS.plus + i18conv("ui.new_instance") + "</button></td>" +
				"</tr>";
		}).join("");
	}

	function versionTypeBadge(type) {
		var cls = type === "release" ? "badge-success" : (type === "snapshot" ? "badge-warning" : "badge-muted");
		return '<span class="badge ' + cls + '">' + escapeHTML(i18conv("ui." + (type || "version"))) + "</span>";
	}

	function viewAccounts() {
		var accounts = state.data.accounts;
		var body = "";
		if (accounts.length) {
			body = '<div class="account-list">' + accounts.map(function (account) {
				var status = account.expired ? '<span class="badge badge-warning">' + i18conv("ui.token_expired") + '</span>' : '<span class="badge badge-success">' + i18conv("ui.ready") + '</span>';
				var actions = "";
				if (!account.default) {
					actions += '<button class="btn btn-sm" type="button" data-action="account-default" data-id="' + attr(account.id) + '">' + ICONS.check + i18conv("ui.use_as_default") + "</button>";
				}
				actions += '<button class="btn btn-ghost btn-sm" type="button" data-action="account-delete" data-id="' + attr(account.id) + '">' + ICONS.trash + i18conv("ui.remove") + "</button>";
				return '<div class="account-row">' +
					'<div class="account-avatar">' + escapeHTML(initial(account.name)) + "</div>" +
					'<div class="account-info"><h3>' + escapeHTML(account.name) +
						(account.default ? ' <span class="badge badge-accent">' + i18conv("ui.default_badge") + '</span>' : "") + " " + status + "</h3>" +
						"<p>" + escapeHTML(i18conv("ui." + account.type)) + " · " + escapeHTML(account.uuid) + "</p></div>" +
					'<div class="account-actions">' + actions + "</div>" +
				"</div>";
			}).join("") + "</div>";
		} else {
			body = '<div class="empty"><h2>' + i18conv("ui.no_accounts_yet") + '</h2><p>' + i18conv("ui.offline_accounts_work_immediately_microsoft_accounts_use_the_device_code_flow_and_can_join_online_mode_servers") + '</p><div class="btn-line"><button class="btn btn-primary" type="button" data-action="add-offline">' + i18conv("ui.add_offline_account") + '</button><button class="btn" type="button" data-action="microsoft-login">' + i18conv("ui.sign_in_with_microsoft") + '</button></div></div>';
		}
		var clientID = state.data.config.auth && state.data.config.auth.microsoft_client_id;
		return '' +
			'<header class="page-head">' +
				"<div><p class=\"eyebrow\">" + i18conv("ui.identity") + "</p><h1>" + i18conv("ui.accounts") + "</h1><p class=\"lead\">" + i18conv("ui.the_selected_account_supplies_the_player_name_uuid_and_access_token_when_the_game_starts") + "</p></div>" +
				'<div class="head-actions"><button class="btn" type="button" data-action="add-offline">' + ICONS.plus + i18conv("ui.offline_account") + "</button>" +
				'<button class="btn btn-primary" type="button" data-action="microsoft-login">' + ICONS.external + i18conv("ui.microsoft_sign_in") + "</button></div>" +
			"</header>" +
			body +
			'<div class="panel mt-16"><div class="panel-head"><h2>' + i18conv("ui.microsoft_client_id") + '</h2></div>' +
				'<p class="muted" style="margin:0;font-size:13px">' +
				(clientID ? i18conv("ui.configured_device_code_sign_in_is_ready") : linkedSentence(i18conv("ui.not_configured_add_an_azure_public_client_id_in_settings_before_signing_in_with_microsoft"), i18conv("ui.settings"), "#/settings")) +
				"</p></div>";
	}

	function viewSettings() {
		var config = state.data.config;
		var javas = state.data.javas;
		var javaValue = config.java_path || "";
		var javaTable = javas.length
			? '<div class="table-wrap mt-16"><table class="data"><thead><tr><th>' + i18conv("ui.java") + '</th><th>' + i18conv("ui.version") + '</th><th>' + i18conv("ui.vendor") + '</th><th></th></tr></thead><tbody>' + javas.map(function (java) {
				return javaRowHTML(java, javaValue);
			}).join("") + "</tbody></table></div>"
			: '<p class="muted mt-16">' + i18conv("ui.no_java_installation_detected_install_java_17_or_newer_or_set_a_path_manually") + '</p>';

		return '' +
			'<header class="page-head"><div><p class="eyebrow">' + i18conv("ui.launcher") + '</p><h1>' + i18conv("ui.settings") + '</h1><p class="lead">' + i18conv("ui.download_sources_java_runtime_and_the_microsoft_application_used_for_device_code_sign_in") + '</p></div></header>' +
			'<form id="settings-form" class="panel">' +
				'<div class="panel-head"><h2>' + i18conv("ui.runtime") + '</h2><p>' + i18conv("ui.saved_in_config_json") + '</p></div>' +
				'<div class="form-grid">' +
					'<div class="field span-2"><label for="field-java_path-button">' + i18conv("ui.java_executable") + '</label>' + pickerField("java_path", javaValue, javaValue || i18conv("ui.auto_detect_2"), false) + '<small>' + i18conv("ui.leave_empty_to_select_the_lowest_compatible_java_automatically") + '</small></div>' +
					'<div class="field"><label for="field-mirror-button">' + i18conv("ui.download_source") + '</label>' + pickerField("mirror", config.download.mirror, mirrorLabel(config.download.mirror), false) + '<small>' + i18conv("ui.mirror_for_the_version_manifest_libraries_and_assets") + '</small></div>' +
					'<div class="field"><label for="settings-concurrency">' + i18conv("ui.download_concurrency") + '</label><input id="settings-concurrency" name="concurrency" type="number" min="1" max="128" value="' + attr(config.download.concurrency) + '"></div>' +
					'<div class="field"><label for="settings-retries">' + i18conv("ui.download_retries") + '</label><input id="settings-retries" name="retries" type="number" min="0" max="20" value="' + attr(config.download.retries) + '"></div>' +
					'<div class="field"><label for="settings-client-id">' + i18conv("ui.microsoft_client_id") + '</label><input id="settings-client-id" name="microsoft_client_id" value="' + attr((config.auth && config.auth.microsoft_client_id) || "") + '" placeholder="' + i18conv("ui.azure_public_client_id") + '"><small>' + i18conv("ui.required_for_microsoft_device_code_sign_in") + '</small></div>' +
					'<div class="field"><label for="settings-curseforge-key">' + i18conv("ui.curseforge_api_key") + '</label><input id="settings-curseforge-key" name="curseforge_api_key" value="' + attr((config.mods && config.mods.curseforge_api_key) || "") + '" placeholder="' + i18conv("ui.curseforge_api_key") + '"><small>' + i18conv("ui.required_for_curseforge_mod_search") + '</small></div>' +
					'<div class="field"><label for="settings-web-address">' + i18conv("ui.web_address") + '</label><input id="settings-web-address" name="web_address" value="' + attr(config.web.address) + '"><small>' + i18conv("ui.restart_amcl_web_to_apply") + '</small></div>' +
					'<div class="field"><label for="settings-web-port">' + i18conv("ui.web_port") + '</label><input id="settings-web-port" name="web_port" type="number" min="1" max="65535" value="' + attr(config.web.port) + '"><small>' + i18conv("ui.restart_amcl_web_to_apply") + '</small></div>' +
					'<div class="field span-2"><label>' + i18conv("ui.data_directory") + '</label><div class="row data-dir-row"><input value="' + attr(state.data.data_dir) + '" readonly><button class="btn btn-sm" type="button" data-action="edit-data-dir">' + escapeHTML(i18conv("ui.change")) + '</button></div><small>' + escapeHTML(defaultLabel(state.data.default_data_dir)) + "</small></div>" +
				"</div>" +
				'<p class="form-error" hidden></p>' +
				'<div class="form-actions"><button class="btn btn-primary" type="submit">' + i18conv("ui.save_settings") + '</button></div>' +
			"</form>" +
			'<div class="panel"><div class="panel-head"><h2>' + i18conv("ui.detected_java") + '</h2><p>' + countLabel(javas.length, "ui.installations_unit") + "</p></div>" + javaTable + "</div>";
	}

	function javaRowHTML(java, activePath) {
		var active = java.path === activePath;
		var action = active
			? '<span class="badge badge-accent">' + i18conv("ui.in_use") + '</span>'
			: '<button class="btn btn-sm" type="button" data-action="use-java" data-path="' + attr(java.path) + '">' + i18conv("ui.use") + '</button>';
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
				action.innerHTML = '<span class="badge badge-accent">' + i18conv("ui.in_use") + '</span>';
			} else {
				action.innerHTML = '<button class="btn btn-sm" type="button" data-action="use-java" data-path="' + attr(row.dataset.javaPath) + '">' + i18conv("ui.use") + '</button>';
			}
		});
	}

	function viewEdit(id) {
		var instance = instanceByName(id);
		if (!instance) {
			return notFound(i18conv("ui.instance_not_found"), i18conv("ui.this_instance_does_not_exist_or_has_been_deleted"), "#/instances", i18conv("ui.back_to_instances"));
		}
		var account = accountById(instance.account_id);
		var accountLabel = account ? account.name : i18conv("ui.use_default_account");
		var javaValue = instance.java_path || "";
		return '<form id="instance-form" data-mode="edit" data-id="' + attr(instance.name) + '">' +
			'<p class="breadcrumb"><a href="#/instances">' + i18conv("ui.instances") + '</a><span>/</span><a href="#/instances/' + encodeURIComponent(instance.name) + '">' + escapeHTML(instance.name) + "</a><span>/</span><span>" + i18conv("ui.general") + "</span></p>" +
			'<header class="page-head"><div><p class="eyebrow">' + i18conv("ui.instance_settings") + '</p><h1>' + i18conv("ui.general") + '</h1><p class="lead">' + escapeHTML(instance.name) + "</p></div>" +
				'<div class="head-actions"><a class="btn" href="#/instances/' + encodeURIComponent(instance.name) + '">' + i18conv("ui.cancel") + '</a><button class="btn btn-primary" type="submit">' + i18conv("ui.save_changes") + '</button></div></header>' +
			'<section class="panel" id="edit-general"><div class="panel-head"><h2>' + i18conv("ui.general") + '</h2></div><div class="form-grid">' +
				'<div class="field span-2"><label for="field-name">' + i18conv("ui.name") + '</label><input id="field-name" name="name" required maxlength="64" value="' + attr(instance.name) + '"></div>' +
				'<div class="field"><label for="field-version-button">' + i18conv("ui.minecraft_version") + '</label>' + pickerField("version", instance.version, instance.version, false) + "</div>" +
				'<div class="field"><label for="field-loader-button">' + i18conv("ui.loader") + '</label>' + pickerField("loader", instance.loader, loaderTypeLabel(instance.loader), false) + "</div>" +
				'<div class="field"><label for="field-loader_version-button">' + i18conv("ui.loader_version") + '</label>' + pickerField("loader_version", instance.loader_version || "", instance.loader_version || i18conv("ui.bundled_with_vanilla"), instance.loader === "vanilla") + '<small id="loader-hint"></small></div>' +
			"</div></section>" +
			'<section class="panel" id="edit-runtime"><div class="panel-head"><h2>' + i18conv("ui.runtime") + '</h2></div><div class="form-grid">' +
				'<div class="field"><label for="field-memory">' + i18conv("ui.maximum_memory_mib") + '</label><input id="field-memory" name="memory_mb" type="number" min="0" max="65536" value="' + attr(instance.memory_mb || 0) + '"><small>' + i18conv("ui.memory_auto_max") + '</small></div>' +
				'<div class="field"><label for="field-min-memory">' + i18conv("ui.initial_memory_mib") + '</label><input id="field-min-memory" name="min_memory_mb" type="number" min="0" max="65536" value="' + attr(instance.min_memory_mb || 0) + '"><small>' + i18conv("ui.memory_auto_min") + '</small></div>' +
				'<div class="field span-2"><label for="field-java_path-button">' + i18conv("ui.java") + '</label>' + pickerField("java_path", javaValue, javaValue || i18conv("ui.auto_detect_2"), false) + "</div>" +
			"</div></section>" +
			'<section class="panel" id="edit-window"><div class="panel-head"><h2>' + i18conv("ui.window") + '</h2></div><div class="form-grid">' +
				'<div class="field"><label for="field-width">' + i18conv("ui.window_width") + '</label><input id="field-width" name="width" type="number" min="0" max="16384" value="' + attr(instance.width || DEFAULTS.width) + '"></div>' +
				'<div class="field"><label for="field-height">' + i18conv("ui.window_height") + '</label><input id="field-height" name="height" type="number" min="0" max="16384" value="' + attr(instance.height || DEFAULTS.height) + '"></div>' +
				'<div class="field span-2"><label class="check"><input id="field-fullscreen" name="fullscreen" type="checkbox"' + (instance.fullscreen ? " checked" : "") + '><span>' + i18conv("ui.start_fullscreen") + '</span></label></div>' +
			"</div></section>" +
			'<section class="panel" id="edit-server"><div class="panel-head"><h2>' + i18conv("ui.server") + '</h2></div><div class="field"><label for="field-server">' + i18conv("ui.server") + '</label><input id="field-server" name="server" value="' + attr(instance.server) + '" placeholder="mc.example.net or mc.example.net:25565"><small>' + i18conv("ui.optional_the_client_joins_this_address_after_start") + '</small></div></section>' +
			'<section class="panel" id="edit-account"><div class="panel-head"><h2>' + i18conv("ui.account") + '</h2></div><div class="field"><label for="field-account_id-button">' + i18conv("ui.account") + '</label>' + pickerField("account_id", instance.account_id || "", accountLabel, false) + "</div></section>" +
			'<p class="form-error" hidden></p>' +
			'<div class="form-actions"><a class="btn" href="#/instances/' + encodeURIComponent(instance.name) + '">' + i18conv("ui.cancel") + '</a><button class="btn btn-primary" type="submit">' + i18conv("ui.save_changes") + '</button></div>' +
		"</form>";
	}

	function viewJob(id) {
		var job = state.jobs.get(id);
		if (!job) {
			return notFound(i18conv("ui.job_not_found"), i18conv("ui.this_task_is_no_longer_available"), "#/", i18conv("ui.back_to_overview"));
		}
		return '' +
			'<p class="breadcrumb"><a href="#/">' + i18conv("ui.overview") + '</a><span>/</span><span>' + i18conv("ui.activity") + '</span></p>' +
			'<header class="page-head"><div><p class="eyebrow">' + escapeHTML(jobLabel(job.kind)) + "</p><h1>" + escapeHTML(job.target || job.id) + "</h1>" +
				'<p class="lead">' + escapeHTML(job.message || job.stage || "") + "</p></div>" +
				'<div class="head-actions">' + ((job.status === "running" || job.status === "queued") ? '<button class="btn btn-danger" type="button" data-action="cancel-job" data-id="' + attr(job.id) + '">' + ICONS.cancel + i18conv("ui.cancel_task") + "</button>" : "") +
				(job.instance_name ? '<a class="btn" href="#/instances/' + encodeURIComponent(job.instance_name) + '">' + i18conv("ui.open_instance") + '</a>' : "") + "</div></header>" +
			progressHTML(job) +
			(job.error ? '<p class="form-error">' + escapeHTML(job.error) + "</p>" : "") +
			consoleHTML(job, false);
	}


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

	function filterVersions() {
		var versions = filterItems(state.versions || [], state.versionQuery, ["id", "type"]);
		var rows = $("#version-rows");
		if (rows) {
			rows.innerHTML = versionRowsHTML(versions.slice(0, 500));
		}
		var label = $("#version-count");
		if (label) {
			label.textContent = countLabel(versions.length, "ui.versions_unit");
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

	function populateLoaderOptions(loader, version, selected) {
		var hidden = $("#field-loader_version");
		var hint = $("#loader-hint");
		if (!hidden || !hint) {
			return;
		}
		state.loaderOptions = [];
		state.loaderContext = null;
		if (loader === "vanilla" || !version) {
			setPickerValue("loader_version", "", i18conv("ui.bundled_with_vanilla"), true);
			hint.textContent = i18conv("ui.vanilla_needs_no_loader_version");
			return;
		}

		setPickerValue("loader_version", "", i18conv("ui.loading"), true);
		hint.textContent = i18conv("ui.loading_2") + " " + loaderName(loader) + " " + i18conv("ui.builds_ellipsis");
		fetchLoaderVersions(loader, version).then(function (versions) {
			if ($("#field-loader") && $("#field-loader").value !== loader) {
				return;
			}
			if ($("#field-version") && $("#field-version").value.trim() !== version) {
				return;
			}
			if (!versions.length) {
				setPickerValue("loader_version", "", i18conv("ui.no_builds_found_for_this_version"), true);
				hint.textContent = i18conv("ui.no_builds_found_for_this_version");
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
			hint.textContent = countLabel(versions.length, "ui.builds_unit");
		}).catch(function (error) {
			setPickerValue("loader_version", "", i18conv("ui.unavailable"), true);
			hint.textContent = errorLabel("ui.could_not_load_builds", error.message);
		});
	}

export { accountsNote, afterRender, applySidebarMode, consoleLink, editSidebarHTML, emptyInstances, filterVersions, instanceCard, javaRowHTML, jobTable, navigate, pageTitle, parseRoute, populateLoaderOptions, refreshState, render, renderSidebar, route, routeKey, runButton, setNav, statCard, toggleSidebar, updateJavaRows, updateLangButton, updateSidebarActive, versionRowsHTML, versionTypeBadge, viewAccounts, viewEdit, viewInstance, viewInstances, viewJob, viewOverview, viewSettings, viewTasks, viewVersions };
