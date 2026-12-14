import { $, escapeHTML, i18conv } from "./core.js";
import { refreshState, route, updateLangButton } from "./views.js";
import { connectEvents, setLive, wire } from "./actions.js";

	function revealApp() {
		document.documentElement.classList.add("is-ready");
	}

	function boot() {
		wire();
		updateLangButton();
		refreshState().then(function () {
			route();
			connectEvents();
			revealApp();
		}).catch(function (error) {
			$("#view").innerHTML = '<div class="empty" style="margin-top:12vh"><h2>' + i18conv("ui.could_not_reach_the_launcher") + '</h2><p>' + escapeHTML(error.message) + '</p><div class="btn-line"><button class="btn btn-primary" type="button" data-action="refresh-state">' + i18conv("ui.retry") + '</button></div></div>';
			setLive(false);
			revealApp();
		});
	}

	export { boot, revealApp };

	boot();
