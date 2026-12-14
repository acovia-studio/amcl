import { $, $$, countLabel, defaultLabel, errorLabel, pageLabel, selectLabel, ICONS, PICKER_CHEVRON, api, attr, closeModal, escapeHTML, formatBytes, formatCount, instanceByName, loaderLabel, notFound, openModal, providerLabel, renderTransfers, setFormBusy, showFormError, state, i18conv, toast } from "./core.js";

	function modSearchHTML(instance) {
		var provider = state.modProvider;
		return '<div data-mods="' + attr(instance.name) + '">' +
			'<div class="mod-search">' +
				'<button class="picker-field mod-provider-button" type="button" data-action="pick-mod-provider" data-id="' + attr(instance.name) + '">' +
					'<span class="picker-value">' + escapeHTML(providerLabel(provider)) + "</span>" + PICKER_CHEVRON +
				"</button>" +
				'<input id="mod-search" type="search" placeholder="' + i18conv("ui.search_mods") + '" value="' + attr(state.modInstance === instance.name ? state.modQuery : "") + '">' +
				'<button class="btn btn-primary" type="button" data-action="search-mods" data-id="' + attr(instance.name) + '">' + i18conv("ui.search") + '</button>' +
			"</div>" +
			'<div id="mod-results">' + modResultsHTML() + "</div>" +
		"</div>";
	}

	function openModsModal(instanceName) {
		var instance = instanceByName(instanceName);
		if (!instance) {
			return;
		}
		if (instance.loader === "vanilla") {
			toast(i18conv("ui.vanilla_instances_cannot_load_mods_use_fabric_quilt_forge_or_neoforge"), "warning");
			return;
		}
		if (state.modInstance !== instanceName) {
			state.modInstance = instanceName;
			state.modQuery = "";
			state.modResults = null;
			state.modError = "";
			state.modLoading = false;
		}
		openModal(i18conv("ui.mods"), modSearchHTML(instance));
		searchMods(instanceName, 0);
	}

	function modSelectionKey(instanceName, filename) {
		return instanceName + "\n" + filename;
	}

	function selectedModFiles(instanceName) {
		var mods = state.installedMods.get(instanceName) || [];
		return mods.filter(function (mod) {
			return state.modSelected.has(modSelectionKey(instanceName, mod.filename));
		}).map(function (mod) {
			return mod.filename;
		});
	}

	function installedModsHTML(instanceName) {
		var mods = state.installedMods.get(instanceName);
		if (!mods) {
			return '<p class="muted">' + i18conv("ui.loading_installed_mods") + '</p>';
		}
		if (!mods.length) {
			return '<p class="muted">' + i18conv("ui.no_mods_installed") + '</p>';
		}
		var selected = selectedModFiles(instanceName).length;
		var all = selected > 0 && selected === mods.length;
		var updateEntry = state.modUpdates.get(instanceName);
		var updateCount = updateEntry ? updateEntry.updates.length : 0;
		var checking = Boolean(updateEntry && updateEntry.loading);
		var toolbar = '<div class="mod-toolbar">' +
			'<label class="check mod-select-all"><input type="checkbox" data-mod-select-all data-id="' + attr(instanceName) + '"' + (all ? " checked" : "") + '><span>' + escapeHTML(i18conv("ui.select_all")) + "</span></label>" +
			'<span class="muted mono" data-mod-selected-count>' + (selected ? escapeHTML(countLabel(selected, "ui.selected_unit")) : "") + "</span>" +
			'<div class="mod-bulk" data-mod-bulk' + (selected ? "" : " hidden") + '>' +
				'<button class="btn btn-sm" type="button" data-action="bulk-mod" data-op="enable">' + escapeHTML(i18conv("ui.enable")) + "</button>" +
				'<button class="btn btn-sm" type="button" data-action="bulk-mod" data-op="disable">' + escapeHTML(i18conv("ui.disable")) + "</button>" +
				'<button class="btn btn-sm btn-danger" type="button" data-action="bulk-mod" data-op="delete">' + escapeHTML(i18conv("ui.delete")) + "</button>" +
			"</div>" +
			'<div class="mod-toolbar-actions"><button class="btn btn-sm" type="button" data-action="check-mod-updates" data-id="' + attr(instanceName) + '"' + (checking ? " disabled" : "") + ">" + escapeHTML(i18conv(checking ? "ui.checking" : "ui.check_updates")) + (updateCount ? ' <span class="badge badge-accent">' + updateCount + "</span>" : "") + "</button></div>" +
		"</div>";
		return toolbar + '<div class="mod-installed-list">' + mods.map(function (mod) {
			var name = mod.filename.replace(/\.disabled$/i, "");
			var label = mod.name || name;
			var checked = state.modSelected.has(modSelectionKey(instanceName, mod.filename));
			var modUpdate = updateEntry && updateEntry.updates.find(function (update) {
				return update.filename === mod.filename;
			});
			return '<div class="mod-installed-row" data-mod-row data-filename="' + attr(mod.filename) + '">' +
				'<label class="mod-check"><input type="checkbox" data-mod-select data-id="' + attr(instanceName) + '" data-filename="' + attr(mod.filename) + '"' + (checked ? " checked" : "") + ' aria-label="' + escapeHTML(selectLabel(name)) + '"></label>' +
				'<div class="mod-installed-name"><code title="' + attr(name) + '">' + escapeHTML(label) + "</code>" +
					'<span class="badge ' + (mod.enabled ? "badge-success" : "") + '">' + escapeHTML(i18conv(mod.enabled ? "ui.enabled" : "ui.disabled")) + "</span>" +
					(modUpdate ? '<span class="badge badge-warning">' + escapeHTML(i18conv("ui.update")) + "</span>" : "") +
				"</div>" +
				'<div class="mod-installed-actions"><span>' + formatBytes(mod.size) + "</span>" +
					'<button class="icon-btn mod-menu" type="button" data-action="mod-menu" data-id="' + attr(instanceName) + '" data-filename="' + attr(mod.filename) + '" data-enabled="' + (mod.enabled ? "1" : "0") + '" aria-label="' + escapeHTML(i18conv("ui.mod_actions")) + '" title="' + escapeHTML(i18conv("ui.mod_actions")) + '">' + ICONS.more + "</button>" +
				"</div>" +
			"</div>";
		}).join("") + "</div>";
	}

	function updateModToolbar(instanceName) {
		var mods = state.installedMods.get(instanceName) || [];
		var selected = selectedModFiles(instanceName).length;
		var selectAll = $("[data-mod-select-all]");
		if (selectAll) {
			selectAll.checked = mods.length > 0 && selected === mods.length;
			selectAll.indeterminate = selected > 0 && selected < mods.length;
		}
		var count = $("[data-mod-selected-count]");
		if (count) {
			count.textContent = selected ? countLabel(selected, "ui.selected_unit") : "";
		}
		var bulk = $("[data-mod-bulk]");
		if (bulk) {
			bulk.hidden = selected === 0;
		}
	}

	function installedModsCount(instanceName) {
		var mods = state.installedMods.get(instanceName);
		if (!mods) {
			return i18conv("ui.loading_installed_mods");
		}
		return countLabel(mods.length, "ui.installed_unit");
	}

	function modResultsHTML() {
		if (state.modLoading) {
			return '<p class="muted">' + i18conv("ui.searching") + '</p>';
		}
		if (state.modError) {
			return '<p class="form-error">' + escapeHTML(state.modError) + "</p>";
		}
		if (state.modResults === null) {
			return '<p class="muted">' + i18conv("ui.search_modrinth_or_curseforge_for_mods_compatible_with_this_instance") + '</p>';
		}
		if (!state.modResults.length) {
			return '<p class="muted">' + i18conv("ui.no_results_2") + '</p>';
		}
		var limit = state.modLimit || 20;
		var total = state.modTotal || state.modResults.length;
		var page = Math.floor(state.modOffset / limit) + 1;
		var pages = Math.max(1, Math.ceil(total / limit));
		var previous = Math.max(0, state.modOffset - limit);
		var next = state.modOffset + limit;
		var pagination = '<div class="mod-pagination">' +
			'<button class="btn btn-sm" type="button" data-action="mod-page" data-offset="' + previous + '"' + (page <= 1 ? " disabled" : "") + ">" + i18conv("ui.previous") + "</button>" +
			'<span class="muted mono">' + escapeHTML(pageLabel(page, pages)) + " · " + escapeHTML(countLabel(total, "ui.results_unit")) + "</span>" +
			'<button class="btn btn-sm" type="button" data-action="mod-page" data-offset="' + next + '"' + (page >= pages ? " disabled" : "") + ">" + i18conv("ui.next") + "</button>" +
		"</div>";
		return '<div class="mod-list">' + state.modResults.map(function (mod) {
			return '<article class="mod-card">' +
				'<div class="mod-card-main"><h3>' + escapeHTML(mod.name) + '</h3><p>' + escapeHTML(mod.description) + "</p>" +
					'<small>' + escapeHTML(mod.author || "—") + " · " + escapeHTML(formatCount(mod.downloads)) + "</small>" +
				"</div>" +
				'<button class="btn btn-primary btn-sm" type="button" data-action="install-mod" data-id="' + attr(mod.id) + '" data-provider="' + attr(mod.provider) + '">' + i18conv("ui.install") + '</button>' +
			"</article>";
		}).join("") + "</div>" + pagination;
	}

	function updateModsPanel(instanceName) {
		var results = $("#mod-results");
		if (results) {
			results.innerHTML = modResultsHTML();
		}
		var installed = $("#mod-installed");
		if (installed) {
			installed.innerHTML = installedModsHTML(instanceName);
		}
		var count = $("#mod-installed-count");
		if (count) {
			count.textContent = installedModsCount(instanceName);
		}
		updateModToolbar(instanceName);
		$$("[data-action='pick-mod-provider'] .picker-value").forEach(function (label) {
			label.textContent = providerLabel(state.modProvider);
		});
	}

	function searchMods(instanceName, offset) {
		var input = $("#mod-search");
		var provider = state.modProvider || "modrinth";
		offset = typeof offset === "number" && offset >= 0 ? offset : 0;
		state.modInstance = instanceName;
		state.modQuery = input ? input.value : state.modQuery;
		state.modOffset = offset;
		state.modResults = null;
		state.modError = "";
		state.modLoading = true;
		updateModsPanel(instanceName);
		var url = "/api/mods/search?instance_name=" + encodeURIComponent(instanceName) +
			"&provider=" + encodeURIComponent(provider) +
			"&offset=" + offset +
			"&limit=" + state.modLimit +
			"&q=" + encodeURIComponent(state.modQuery);
		api(url).then(function (data) {
			if (state.modInstance === instanceName && state.modProvider === provider) {
				state.modResults = data.projects || [];
				state.modTotal = data.total || state.modResults.length;
				state.modOffset = data.offset || offset;
				state.modLimit = data.limit || state.modLimit;
			}
		}).catch(function (error) {
			if (state.modInstance === instanceName && state.modProvider === provider) {
				state.modResults = null;
				state.modError = error.message;
			}
		}).finally(function () {
			state.modLoading = false;
			if (state.modInstance === instanceName) {
				updateModsPanel(instanceName);
			}
		});
	}

	function loadInstalledMods(instanceName, force) {
		if (!force && state.installedMods.has(instanceName)) {
			return;
		}
		api("/api/instances/" + encodeURIComponent(instanceName) + "/mods").then(function (data) {
			state.installedMods.set(instanceName, data.mods || []);
		}).catch(function () {
			state.installedMods.set(instanceName, []);
		}).finally(function () {
			if (state.active.name === "mods" && state.active.key === instanceName && $("#mod-installed")) {
				updateModsPanel(instanceName);
			}
		});
	}

	function loadModUpdates(instanceName, force) {
		var entry = state.modUpdates.get(instanceName);
		if (!force && entry) {
			return Promise.resolve(entry.updates || []);
		}
		if (entry && entry.loading && entry.promise) {
			return entry.promise;
		}
		var promise = api("/api/instances/" + encodeURIComponent(instanceName) + "/mods/updates").then(function (data) {
			var updates = data.updates || [];
			state.modUpdates.set(instanceName, { loading: false, updates: updates, error: "" });
			return updates;
		}).catch(function (error) {
			state.modUpdates.set(instanceName, {
				loading: false,
				updates: entry ? entry.updates : [],
				error: error.message
			});
			return [];
		}).finally(function () {
			if (state.active.name === "mods" && state.active.key === instanceName && $("#mod-installed")) {
				updateModsPanel(instanceName);
			}
		});
		state.modUpdates.set(instanceName, {
			loading: true,
			updates: entry ? entry.updates : [],
			error: "",
			promise: promise
		});
		if (state.active.name === "mods" && state.active.key === instanceName) {
			updateModsPanel(instanceName);
		}
		return promise;
	}

	function viewInstanceMods(id) {
		var instance = instanceByName(id);
		if (!instance) {
			return notFound(i18conv("ui.instance_not_found"), i18conv("ui.this_instance_does_not_exist_or_has_been_deleted"), "#/instances", i18conv("ui.back_to_instances"));
		}
		var header = '<p class="breadcrumb"><a href="#/instances">' + i18conv("ui.instances") + '</a><span>/</span><a href="#/instances/' + encodeURIComponent(instance.name) + '">' + escapeHTML(instance.name) + "</a><span>/</span><span>" + i18conv("ui.mods") + "</span></p>" +
			'<header class="page-head"><div><p class="eyebrow">' + i18conv("ui.instance") + '</p><h1>' + i18conv("ui.mods") + '</h1><p class="lead">' + escapeHTML(instance.name) + " · " + escapeHTML(instance.version) + " · " + escapeHTML(loaderLabel(instance)) + "</p></div>" +
				'<div class="head-actions"><a class="btn" href="#/instances/' + encodeURIComponent(instance.name) + '/edit">' + i18conv("ui.general") + '</a><a class="btn" href="#/instances/' + encodeURIComponent(instance.name) + '">' + i18conv("ui.back") + '</a></div></header>';
		if (instance.loader === "vanilla") {
			return header + '<div class="empty"><h2>' + i18conv("ui.mods_disabled") + '</h2><p>' + i18conv("ui.vanilla_instances_cannot_load_mods_use_fabric_quilt_forge_or_neoforge") + '</p></div>';
		}
		return header +
			'<section class="panel"><div class="panel-head"><h2>' + i18conv("ui.installed_mods") + '</h2>' +
				'<div class="panel-actions"><span class="muted mono" id="mod-installed-count">' + escapeHTML(installedModsCount(instance.name)) + "</span>" +
				'<button class="btn btn-primary btn-sm" type="button" data-action="open-mods" data-id="' + attr(instance.name) + '">' + i18conv("ui.add_mods") + '</button></div>' +
			"</div>" +
				'<div id="mod-installed">' + installedModsHTML(instance.name) + "</div></section>";
	}

	function openModUpdateModal(instanceName, updates) {
		if (!updates.length) {
			toast(i18conv("ui.all_mods_are_up_to_date"), "success");
			return;
		}
		state.pendingModUpdates = { instanceName: instanceName, updates: updates };
		var rows = updates.map(function (update, index) {
			var label = update.name || update.filename;
			return '<label class="check mod-update-row"><input type="checkbox" name="update" value="' + index + '" checked>' +
				'<span><strong>' + escapeHTML(label) + '</strong><small class="mono">' +
					escapeHTML(update.current_version || "") + " → " + escapeHTML(update.latest_version || "") +
				"</small></span></label>";
		}).join("");
		openModal(i18conv("ui.update_mods"), '' +
			'<form id="mod-update-form">' +
				'<p style="margin-top:0">' + escapeHTML(i18conv("ui.select_the_mods_to_update")) + "</p>" +
				'<div class="mod-update-list">' + rows + "</div>" +
				'<label class="check mod-update-deps"><input id="mod-update-dependencies" type="checkbox" checked><span>' + escapeHTML(i18conv("ui.also_update_required_dependencies")) + "</span></label>" +
				'<p class="form-error" hidden></p>' +
				'<div class="form-actions"><button class="btn" type="button" data-action="close-modal">' + escapeHTML(i18conv("ui.cancel")) + '</button><button class="btn btn-primary" type="submit">' + escapeHTML(i18conv("ui.update")) + "</button></div>" +
			"</form>");
	}

	function openDeleteModsModal(instanceName, filenames) {
		var label = filenames.length === 1
			? filenames[0].replace(/\.disabled$/i, "")
			: countLabel(filenames.length, "ui.mods_unit");
		openModal(i18conv(filenames.length === 1 ? "ui.delete_mod" : "ui.delete_mods"), '' +
			'<form id="mod-delete-form" data-id="' + attr(instanceName) + '">' +
				filenames.map(function (filename) {
					return '<input type="hidden" name="filename" value="' + attr(filename) + '">';
				}).join("") +
				'<p style="margin-top:0">' + escapeHTML(i18conv("ui.delete_selected_mods")) + "</p>" +
				'<p class="mono">' + escapeHTML(label) + "</p>" +
				'<p class="muted">' + escapeHTML(i18conv("ui.file_removed")) + "</p>" +
				'<p class="form-error" hidden></p>' +
				'<div class="form-actions"><button class="btn" type="button" data-action="close-modal">' + i18conv("ui.cancel") + '</button><button class="btn btn-danger" type="submit">' + i18conv("ui.delete_mod") + '</button></div>' +
			"</form>");
	}

	function toggleMod(instanceName, filename, enabled) {
		return api("/api/instances/" + encodeURIComponent(instanceName) + "/mods/" + encodeURIComponent(filename), {
			method: "PATCH",
			body: { enabled: enabled }
		}).then(function () {
			toast(i18conv(enabled ? "ui.mod_enabled" : "ui.mod_disabled"), "success");
			state.modSelected.delete(modSelectionKey(instanceName, filename));
			loadInstalledMods(instanceName, true);
		}).catch(function (error) {
			toast(error.message, "error");
		});
	}

	function bulkModAction(op) {
		var instanceName = state.active.key;
		var files = selectedModFiles(instanceName);
		if (!files.length) {
			return;
		}
		if (op === "delete") {
			openDeleteModsModal(instanceName, files);
			return;
		}
		var enabled = op === "enable";
		Promise.all(files.map(function (filename) {
			return api("/api/instances/" + encodeURIComponent(instanceName) + "/mods/" + encodeURIComponent(filename), {
				method: "PATCH",
				body: { enabled: enabled }
			});
		})).then(function () {
			toast(i18conv(enabled ? "ui.mods_enabled" : "ui.mods_disabled"), "success");
			files.forEach(function (filename) {
				state.modSelected.delete(modSelectionKey(instanceName, filename));
			});
			loadInstalledMods(instanceName, true);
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
			showFormError(form, i18conv("ui.select_at_least_one_mod"));
			return;
		}
		var dependencies = $("#mod-update-dependencies", form).checked;
		setFormBusy(form, true);
		api("/api/instances/" + encodeURIComponent(pending.instanceName) + "/mods/update", {
			method: "POST",
			body: { updates: selected, dependencies: dependencies }
		}).then(function (data) {
			if (data && data.job) {
				state.jobs.set(data.job.id, data.job);
				renderTransfers();
			}
			state.pendingModUpdates = null;
			closeModal();
			toast(i18conv("ui.update_started"), "success");
		}).catch(function (error) {
			showFormError(form, error.message);
			setFormBusy(form, false);
		});
	}

export { bulkModAction, handleModUpdateSubmit, installedModsCount, installedModsHTML, loadInstalledMods, loadModUpdates, modResultsHTML, modSearchHTML, modSelectionKey, openDeleteModsModal, openModUpdateModal, openModsModal, searchMods, selectedModFiles, toggleMod, updateModToolbar, updateModsPanel, viewInstanceMods };
