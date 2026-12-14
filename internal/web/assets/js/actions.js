import { $, $$, countLabel, defaultLabel, errorLabel, pageLabel, selectLabel, LOADERS, MIRRORS, accountById, api, appendLog, attr, closeModal, closePicker, closeSelectPopover, cssEscape, escapeHTML, fetchLoaderVersions, formatDate, i18n, instanceByName, isTerminal, loadVersions, loaderName, loaderTypeLabel, mirrorLabel, openModal, openPicker, openSelectPopover, pickerField, progressPercent, progressText, renderConsole, renderPicker, renderTransfers, setFormBusy, setPickerValue, showFormError, state, statusBadge, i18conv, toast } from "./core.js";
import { bulkModAction, handleModUpdateSubmit, loadInstalledMods, loadModUpdates, modSelectionKey, openDeleteModsModal, openModUpdateModal, openModsModal, searchMods, toggleMod, updateModToolbar } from "./mods.js";
import { filterVersions, navigate, populateLoaderOptions, refreshState, render, renderSidebar, route, setNav, toggleSidebar, updateJavaRows, updateLangButton } from "./views.js";

	function startInstall(id) {
		return api("/api/instances/" + encodeURIComponent(id) + "/install", { method: "POST" }).then(function (data) {
			if (data && data.job) {
				state.jobs.set(data.job.id, data.job);
			}
			toast(i18conv("ui.install_started"), "success");
			return refreshState().then(function () {
				navigate("/instances/" + encodeURIComponent(id));
				render();
			});
		});
	}

	function startLaunch(id) {
		var instance = instanceByName(id);
		if (!state.data.accounts.length) {
			toast(i18conv("ui.add_an_account_before_launching"), "warning");
			navigate("/accounts");
			return Promise.resolve();
		}
		var payload = { account_id: instance && instance.account_id ? instance.account_id : "" };
		return api("/api/instances/" + encodeURIComponent(id) + "/launch", { method: "POST", body: payload }).then(function (data) {
			if (data && data.job) {
				state.jobs.set(data.job.id, data.job);
			}
			toast(i18conv("ui.launch_started"), "success");
			return refreshState().then(function () {
				navigate("/instances/" + encodeURIComponent(id));
				render();
			});
		});
	}

	function stopInstance(id) {
		return api("/api/instances/" + encodeURIComponent(id) + "/stop", { method: "POST" }).then(function () {
			toast(i18conv("ui.stop_requested"), "success");
		});
	}

	function deleteInstance(id, deleteFiles) {
		var url = "/api/instances/" + encodeURIComponent(id) + (deleteFiles ? "?files=1" : "");
		return api(url, { method: "DELETE" }).then(function () {
			closeModal();
			toast(i18conv("ui.instance_deleted"), "success");
			return refreshState().then(function () {
				navigate("/instances");
				render();
			});
		});
	}

	/* ---------------------------------------------------------------------
	 * modals
	 * ------------------------------------------------------------------- */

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
						'<div class="field span-2"><label for="field-name">' + i18conv("ui.name") + '</label><input id="field-name" name="name" required maxlength="64" placeholder="' + i18conv("ui.my_survival_world") + '"></div>' +
						'<div class="field"><label for="field-version-button">' + i18conv("ui.minecraft_version") + '</label>' + pickerField("version", current, current || i18conv("ui.select_version"), false) + '<small>' + i18conv("ui.pick_a_release_from_the_version_list") + '</small></div>' +
						'<div class="field"><label for="field-loader-button">' + i18conv("ui.loader") + '</label>' + pickerField("loader", "vanilla", i18conv("ui.vanilla"), false) + "</div>" +
						'<div class="field"><label for="field-loader_version-button">' + i18conv("ui.loader_version") + '</label>' + pickerField("loader_version", "", i18conv("ui.bundled_with_vanilla"), true) + '<small id="loader-hint">' + i18conv("ui.vanilla_needs_no_loader_version") + '</small></div>' +
						'<div class="field span-2"><label for="field-server">' + i18conv("ui.server") + '</label><input id="field-server" name="server" placeholder="mc.example.net or mc.example.net:25565"><small>' + i18conv("ui.optional_the_client_joins_this_address_after_start") + '</small></div>' +
						'<div class="field"><label for="field-account_id-button">' + i18conv("ui.account") + '</label>' + pickerField("account_id", "", i18conv("ui.use_default_account"), false) + "</div>" +
						'<div class="field"><label for="field-java_path-button">' + i18conv("ui.java") + '</label>' + pickerField("java_path", "", i18conv("ui.auto_detect_2"), false) + "</div>" +
						'<div class="field span-2"><label class="check"><input id="field-fullscreen" name="fullscreen" type="checkbox" checked><span>' + i18conv("ui.start_fullscreen") + '</span></label></div>' +
					"</div>" +
					'<p class="form-error" hidden></p>' +
					'<div class="form-actions"><button class="btn" type="button" data-action="close-modal">' + i18conv("ui.cancel") + '</button><button class="btn btn-primary" type="submit">' + i18conv("ui.create_instance") + '</button></div>' +
				"</form>";
			openModal(i18conv("ui.new_instance"), body);
			updateSuggestedName();
		};

		if (state.versions === null) {
			loadVersions(state.versionsAll).then(start).catch(function (error) {
				toast(errorLabel("ui.could_not_load_versions", error.message), "error");
				start();
			});
		} else {
			start();
		}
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
				title: i18conv("ui.select_minecraft_version"),
				search: i18conv("ui.search_versions"),
				options: options,
				selected: current,
				onSelect: function (value) {
					setPickerValue("version", value, value, false);
					var loader = $("#field-loader");
					if (loader && loader.value !== "vanilla") {
						populateLoaderOptions(loader.value, value, "");
					}
					updateSuggestedName();
				}
			});
		};
		if (state.versions === null) {
			loadVersions(state.versionsAll).then(open).catch(function (error) {
				toast(errorLabel("ui.could_not_load_versions", error.message), "error");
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
				title: i18conv("ui.select") + " " + loaderName(loader) + " " + i18conv("ui.version"),
				search: i18conv("ui.search_builds"),
				options: versions.map(function (item) {
					return { value: item.version, label: item.version, stable: item.stable };
				}),
				selected: current,
				onSelect: function (value) {
					setPickerValue("loader_version", value, value, false);
					updateSuggestedName();
				}
			});
		};
		if (state.loaderContext && state.loaderContext.loader === loader && state.loaderContext.version === version && state.loaderOptions.length) {
			open(state.loaderOptions);
			return;
		}
		fetchLoaderVersions(loader, version).then(open).catch(function (error) {
			toast(errorLabel("ui.could_not_load_builds", error.message), "error");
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
			updateSuggestedName();
		});
	}

	function openAccountPicker() {
		var hidden = $("#field-account_id");
		var current = hidden ? hidden.value : "";
		var options = [{ value: "", label: i18conv("ui.use_default_account") }];
		state.data.accounts.forEach(function (account) {
			options.push({ value: account.id, label: account.name, meta: i18conv("ui." + account.type) });
		});
		openPicker({
			title: i18conv("ui.select_account"),
			search: i18conv("ui.search_accounts"),
			searchable: state.data.accounts.length > 5,
			options: options,
			selected: current,
			onSelect: function (value) {
				var selected = value ? accountById(value) : null;
				setPickerValue("account_id", value, selected ? selected.name : i18conv("ui.use_default_account"), false);
			}
		});
	}

	function openJavaPicker() {
		var hidden = $("#field-java_path");
		var current = hidden ? hidden.value : "";
		var options = [{ value: "", label: i18conv("ui.auto_detect_2") }];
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
			title: i18conv("ui.select_java"),
			search: i18conv("ui.search_java_installations"),
			searchable: state.data.javas.length > 5,
			options: options,
			selected: current,
			allowCustom: true,
			customPlaceholder: i18conv("ui.custom_java_path"),
			onSelect: function (value) {
				setPickerValue("java_path", value, value || i18conv("ui.auto_detect_2"), false);
			updateJavaRows(value);
			}
		});
	}

	function openMirrorPicker() {
		var hidden = $("#field-mirror");
		var current = hidden ? hidden.value : "mojang";
		openPicker({
			title: i18conv("ui.select_download_source"),
			searchable: false,
			options: MIRRORS.map(function (item) {
				return { value: item.value, label: i18conv(item.key) };
			}),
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
		openModal(i18conv("ui.delete_instance"), '' +
			'<form id="delete-instance-form" data-id="' + attr(instance.name) + '">' +
				'<p style="margin-top:0">' + escapeHTML(i18conv("ui.delete_this_instance")) + "</p>" +
				'<p class="mono">' + escapeHTML(instance.name) + "</p>" +
				'<p class="muted">' + escapeHTML(i18conv("ui.this_removes_instance")) + "</p>" +
				'<label class="check"><input name="delete_files" type="checkbox"><span>' + i18conv("ui.also_delete_the_game_directory") + '<small class="mono">' + escapeHTML(instance.game_dir) + "</small></span></label>" +
				'<p class="form-error" hidden></p>' +
				'<div class="form-actions"><button class="btn" type="button" data-action="close-modal">' + i18conv("ui.cancel") + '</button><button class="btn btn-danger" type="submit">' + i18conv("ui.delete_instance") + '</button></div>' +
			"</form>");
	}

	function openModpackModal() {
		openModal(i18conv("ui.import_modpack"), '' +
			'<form id="modpack-form">' +
				'<div class="field"><label for="modpack-url">' + i18conv("ui.modpack_url") + '</label><input id="modpack-url" name="url" placeholder="https://example.com/pack.mrpack" autocomplete="off"><small>' + i18conv("ui.direct_mrpack_or_curseforge_zip_url") + '</small></div>' +
				'<div class="field"><label for="modpack-file">' + i18conv("ui.or_choose_a_file") + '</label><div class="file-field"><input id="modpack-file" name="file" type="file" accept=".mrpack,.zip" data-file-input><label class="btn btn-sm" for="modpack-file">' + i18conv("ui.choose_file") + '</label><span class="file-field-name" data-file-name>' + i18conv("ui.no_file_selected") + '</span></div><small>' + i18conv("ui.the_file_is_read_by_the_local_launcher") + '</small></div>' +
				'<p class="form-error" hidden></p>' +
				'<div class="form-actions"><button class="btn" type="button" data-action="close-modal">' + i18conv("ui.cancel") + '</button><button class="btn btn-primary" type="submit">' + i18conv("ui.import") + '</button></div>' +
			"</form>");
	}

	function openDataDirModal() {
		var current = state.data.data_dir || "";
		var fallback = state.data.default_data_dir || "";
		var source = state.data.data_dir_source || "";
		var note = source === "flag" || source === "env"
			? '<p class="form-error">' + escapeHTML(i18conv("ui.this_launch_is_overridden_by_data_dir_or_amcl_data_dir")) + "</p>"
			: "";
		openModal(i18conv("ui.data_directory"), '' +
			'<form id="data-dir-form">' +
				'<div class="field"><label for="data-dir-input">' + escapeHTML(i18conv("ui.root_directory")) + '</label>' +
					'<input id="data-dir-input" name="path" value="' + attr(current) + '" placeholder="' + attr(fallback) + '" autocomplete="off">' +
					'<small>' + escapeHTML(defaultLabel(fallback)) + "</small></div>" +
				note +
				'<p class="muted">' + escapeHTML(i18conv("ui.instances_libraries_assets_and_versions_are_stored_here_restart_amcl_web_to_apply_existing_files_are_not_moved")) + "</p>" +
				'<p class="form-error" hidden></p>' +
				'<div class="form-actions"><button class="btn" type="button" data-action="use-default-data-dir">' + escapeHTML(i18conv("ui.use_default")) + '</button><button class="btn btn-primary" type="submit">' + escapeHTML(i18conv("ui.save")) + "</button></div>" +
			"</form>");
	}

	function openOfflineModal() {
		openModal(i18conv("ui.add_offline_account"), '' +
			'<form id="offline-form">' +
				'<div class="field"><label for="offline-name">' + i18conv("ui.player_name") + '</label><input id="offline-name" name="name" required maxlength="16" placeholder="Steve"><small>' + i18conv("ui.offline_mode_works_on_servers_that_do_not_verify_accounts") + '</small></div>' +
				'<p class="form-error" hidden></p>' +
				'<div class="form-actions"><button class="btn" type="button" data-action="close-modal">' + i18conv("ui.cancel") + '</button><button class="btn btn-primary" type="submit">' + i18conv("ui.add_account") + '</button></div>' +
			"</form>");
	}

	function openMicrosoftModal() {
		var configured = Boolean(state.data.config.auth && state.data.config.auth.microsoft_client_id);
		openModal(i18conv("ui.microsoft_sign_in"), '' +
			'<form id="microsoft-form">' +
				(!configured ? '<div class="field"><label for="ms-client-id">' + i18conv("ui.azure_public_client_id") + '</label><input id="ms-client-id" name="client_id" placeholder="00000000-0000-0000-0000-000000000000"><small>' + i18conv("ui.also_saved_in_settings_for_later_sign_ins") + '</small></div>' : '<p class="muted" style="margin-top:0">' + i18conv("ui.the_launcher_will_request_a_device_code_open_the_microsoft_page_enter_the_code_and_approve_the_sign_in") + '</p>') +
				'<p class="form-error" hidden></p>' +
				'<div id="ms-login-state"></div>' +
				'<div class="form-actions"><button class="btn" type="button" data-action="close-modal">' + i18conv("ui.close") + '</button><button class="btn btn-primary" type="submit">' + i18conv("ui.start_sign_in") + '</button></div>' +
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
				"<p style=\"margin:0\" class=\"muted\">" + i18conv("ui.open_the_link_below_and_enter_this_code") + "</p>" +
				'<div class="code">' + escapeHTML(code.user_code) + "</div>" +
				'<a class="url" href="' + attr(code.verification_uri) + '" target="_blank" rel="noopener">' + escapeHTML(code.verification_uri) + "</a>" +
				"</div>";
		}
		html += '<div class="row mt-16">' + statusBadge(job.status) + '<span class="muted">' + escapeHTML(job.message || job.stage || i18conv("ui.waiting_for_microsoft")) + "</span></div>";
		if (job.error) {
			html += '<p class="form-error">' + escapeHTML(job.error) + "</p>";
		}
		container.innerHTML = html;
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
							toast(i18conv("ui.microsoft_account_added"), "success");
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
		text.textContent = ok ? i18conv("ui.live") : i18conv("ui.reconnecting");
	}

	function canRefreshView() {
		if (!$("#modal-backdrop").hidden || !$("#picker-backdrop").hidden) {
			return false;
		}
		return state.active.name !== "edit";
	}

	function connectEvents() {
		if (!window.EventSource) {
			setLive(false);
			return;
		}
		var connected = false;
		var source = new EventSource("/api/events");
		source.onopen = function () {
			setLive(true);
			if (connected) {
				refreshState().then(function () {
					if (canRefreshView()) {
						render();
					}
				}).catch(function () { });
			}
			connected = true;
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
				if (merged.kind === "modpack") {
					if (merged.status === "succeeded") {
						toast(i18conv("ui.modpack_imported"), "success");
					} else if (merged.error) {
						toast(merged.error, "error");
					}
				}
				if (merged.kind === "mod" || merged.kind === "mod-update") {
					if (merged.status === "succeeded") {
						toast(i18conv(merged.kind === "mod-update" ? "ui.mods_updated_restart_the_game_to_load_them" : "ui.mod_installed_restart_the_game_to_load_it"), "success");
					} else if (merged.error) {
						toast(merged.error, "error");
					}
					if (merged.instance_name) {
						state.modUpdates.delete(merged.instance_name);
						loadInstalledMods(merged.instance_name, true);
						if (state.active.name === "mods" && state.active.key === merged.instance_name) {
							loadModUpdates(merged.instance_name, true);
						}
					}
				}
				refreshState().then(function () {
					if (merged.kind === "modpack" && merged.status === "succeeded" && merged.result && merged.result.name) {
						navigate("/instances/" + encodeURIComponent(merged.result.name));
						return;
					}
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

	function updateJobDOM(job) {
		var fill = document.querySelector('[data-job-fill="' + cssEscape(job.id) + '"]');
		if (fill) {
			fill.style.width = progressPercent(job).toFixed(1) + "%";
		}
		var stage = document.querySelector('[data-progress-job="' + cssEscape(job.id) + '"] .progress-stage');
		if (stage) {
			stage.textContent = job.stage || job.status || "";
		}
		var message = document.querySelector('[data-job-message="' + cssEscape(job.id) + '"]');
		if (message) {
			message.textContent = job.message || "";
		}
		var status = document.querySelector('[data-job-status="' + cssEscape(job.id) + '"]');
		if (status) {
			status.innerHTML = statusBadge(job.status);
		}
		var meta = document.querySelector('[data-progress-job="' + cssEscape(job.id) + '"] .progress-meta span:first-child');
		if (meta) {
			meta.textContent = progressText(job);
		}
	}

	/* ---------------------------------------------------------------------
	 * forms
	 * ------------------------------------------------------------------- */

	function handleInstanceSubmit(form) {
		var data = new FormData(form);
		var loader = String(data.get("loader") || "vanilla");
		var existing = form.dataset.mode === "edit" ? instanceByName(form.dataset.id) : null;
		var payload = Object.assign({}, existing || {});
		delete payload.running;
		Object.assign(payload, {
			name: String(data.get("name") || "").trim(),
			version: String(data.get("version") || "").trim(),
			loader: loader,
			loader_version: loader === "vanilla" ? "" : String(data.get("loader_version") || "").trim(),
			memory_mb: Number(data.get("memory_mb")) || 0,
			min_memory_mb: Number(data.get("min_memory_mb")) || 0,
			width: Number(data.get("width")) || 0,
			height: Number(data.get("height")) || 0,
			fullscreen: data.get("fullscreen") === "on",
			server: String(data.get("server") || "").trim(),
			account_id: String(data.get("account_id") || ""),
			java_path: String(data.get("java_path") || "").trim()
		});
		if (!payload.name || !payload.version) {
			showFormError(form, i18conv("ui.name_and_minecraft_version_are_required"));
			return;
		}
		if (loader !== "vanilla" && !payload.loader_version) {
			showFormError(form, i18conv("ui.choose_a_loader_version_or_switch_to_vanilla"));
			return;
		}
		setFormBusy(form, true);
		var method = existing ? "PUT" : "POST";
		var path = existing ? "/api/instances/" + encodeURIComponent(existing.name) : "/api/instances";
		api(path, { method: method, body: payload }).then(function (response) {
			var instance = response.instance;
			if (!$("#modal-backdrop").hidden) {
				closeModal();
			}
			toast(i18conv(existing ? "ui.instance_updated" : "ui.instance_created"), "success");
			return refreshState().then(function () {
				if (!existing && instance) {
					return startInstall(instance.name);
				}
				navigate("/instances/" + encodeURIComponent(instance.name));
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
			toast(i18conv("ui.settings_saved"), "success");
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
			toast(i18conv("ui.offline_account_added"), "success");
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

	function handleModpackSubmit(form) {
		var file = $("#modpack-file").files[0];
		var url = String(new FormData(form).get("url") || "").trim();
		if (!file && !url) {
			showFormError(form, i18conv("ui.url_or_file_is_required"));
			return;
		}
		setFormBusy(form, true);
		var request;
		if (file) {
			var data = new FormData();
			data.append("file", file);
			request = api("/api/modpacks/import", { method: "POST", body: data });
		} else {
			request = api("/api/modpacks/install", { method: "POST", body: { url: url } });
		}
		request.then(function (response) {
			if (response && response.job) {
				state.jobs.set(response.job.id, response.job);
				renderTransfers();
			}
			closeModal();
			toast(i18conv("ui.modpack_import_started"), "success");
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
			toast(i18conv(data.restart_required ? "ui.saved_restart_amcl_web_to_apply" : "ui.data_directory_saved"), "success");
		}).catch(function (error) {
			showFormError(form, error.message);
			setFormBusy(form, false);
		});
	}

	function handleDeleteMod(form) {
		var instanceName = form.dataset.id;
		var files = $$('input[name="filename"]', form).map(function (input) {
			return input.value;
		});
		if (!files.length) {
			return;
		}
		setFormBusy(form, true);
		Promise.all(files.map(function (filename) {
			return api("/api/instances/" + encodeURIComponent(instanceName) + "/mods/" + encodeURIComponent(filename), {
				method: "DELETE"
			});
		})).then(function () {
			closeModal();
			toast(i18conv(files.length === 1 ? "ui.mod_removed" : "ui.mods_removed"), "success");
			files.forEach(function (filename) {
				state.modSelected.delete(modSelectionKey(instanceName, filename));
			});
			loadInstalledMods(instanceName, true);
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
			toast(i18conv("ui.account_removed"), "success");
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
		document.addEventListener("change", function (event) {
			if (!event.target || !event.target.closest) {
				return;
			}
			var input = event.target.closest("[data-file-input]");
			if (!input) {
				return;
			}
			var field = input.closest(".file-field");
			var name = field ? field.querySelector("[data-file-name]") : null;
			if (!name) {
				return;
			}
			name.textContent = input.files && input.files[0] ? input.files[0].name : i18conv("ui.no_file_selected");
		});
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
					var instance = instanceByName(id);
					if (instance) {
						navigate("/instances/" + encodeURIComponent(instance.name) + "/edit");
					}
					break;
				case "delete-instance":
					var doomed = instanceByName(id);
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
						toast(i18conv("ui.task_cancelled"), "success");
					}).catch(function (error) { toast(error.message, "error"); });
					break;
				case "refresh-state":
					refreshState().then(function () {
						render();
						toast(i18conv("ui.state_refreshed"), "success");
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
					var modInstanceName = modsSection ? modsSection.dataset.mods : state.active.key;
					api("/api/instances/" + encodeURIComponent(modInstanceName) + "/mods", {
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
						{ value: "check-update", label: i18conv("ui.check_update") },
						{ value: "toggle", label: menuEnabled ? i18conv("ui.disable") : i18conv("ui.enable") },
						{ value: "delete", label: i18conv("ui.delete_mod"), danger: true }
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
				case "import-modpack":
					openModpackModal();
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
						toast(i18conv("ui.folder_opened"), "success");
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
					openSelectPopover(target, [
						{ value: "en", label: "English" },
						{ value: "zh-CN", label: "中文" },
						{ value: "zh-TW", label: "繁體中文" }
					], i18n.lang, function (value) {
						i18n.setLang(value);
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
						toast(i18conv("ui.default_account_changed"), "success");
						return refreshState().then(render);
					}).catch(function (error) { toast(error.message, "error"); });
					break;
				case "account-delete":
					var account = accountById(id);
					if (account) {
						openModal(i18conv("ui.remove_account"), '' +
							'<form id="account-delete-form" data-id="' + attr(account.id) + '">' +
								'<p style="margin-top:0">' + escapeHTML(i18conv("ui.remove_this_account")) + "</p>" +
								'<p class="mono">' + escapeHTML(account.name) + "</p>" +
								'<p class="muted">' + escapeHTML(i18conv("ui.local_files_untouched")) + "</p>" +
								'<p class="form-error" hidden></p>' +
								'<div class="form-actions"><button class="btn" type="button" data-action="close-modal">' + i18conv("ui.cancel") + '</button><button class="btn btn-danger" type="submit">' + i18conv("ui.remove_account") + '</button></div>' +
							"</form>");
					}
					break;
				case "use-java":
					var javaPath = target.dataset.path || "";
					setPickerValue("java_path", javaPath, javaPath || i18conv("ui.auto_detect_2"), false);
					updateJavaRows(javaPath);
					toast(i18conv("ui.java_path_selected_save_settings_to_apply"), "success");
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
				case "modpack-form":
					handleModpackSubmit(form);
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
				renderSidebar();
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

export { connectEvents, deleteInstance, handleAccountDelete, handleDataDir, handleDeleteInstance, handleDeleteMod, handleEvent, handleInstanceSubmit, handleMicrosoftSubmit, handleModpackSubmit, handleOfflineSubmit, handleSettingsSubmit, openAccountPicker, openDataDirModal, openDeleteModal, openInstanceModal, openJavaPicker, openLoaderPicker, openLoaderTypePicker, openMicrosoftModal, openMirrorPicker, openModpackModal, openOfflineModal, openPickerForField, openVersionPicker, renderLoginState, setLive, startInstall, startLaunch, stopInstance, suggestedInstanceName, updateJobDOM, updateSuggestedName, watchLoginJob, wire };
