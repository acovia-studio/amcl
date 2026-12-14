(function () {
	"use strict";

	var KEY = "amcl-theme";
	var root = document.documentElement;

	function stored() {
		try {
			var value = localStorage.getItem(KEY);
			if (value === "light" || value === "dark") {
				return value;
			}
		} catch (error) {
			/* ignore */
		}
		return "";
	}

	var theme = stored();
	if (theme) {
		root.dataset.theme = theme;
	}

	function applyThemeColor() {
		if (!document.body) {
			return;
		}
		var meta = document.querySelector('meta[name="theme-color"]');
		if (!meta) {
			meta = document.createElement("meta");
			meta.setAttribute("name", "theme-color");
			document.head.appendChild(meta);
		}
		meta.setAttribute("content", getComputedStyle(document.body).backgroundColor);
	}

	function commitTheme(next) {
		root.dataset.theme = next;
		try {
			localStorage.setItem(KEY, next);
		} catch (error) {
			/* ignore */
		}
		applyThemeColor();
	}

	function toggleTheme() {
		var system = window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
		var current = root.dataset.theme || system;
		var next = current === "dark" ? "light" : "dark";

		if (document.startViewTransition) {
			root.classList.add("theme-instant");
			var transition = document.startViewTransition(function () {
				commitTheme(next);
			});
			transition.finished.finally(function () {
				root.classList.remove("theme-instant");
			});
			return;
		}
		commitTheme(next);
	}

	window.addEventListener("load", applyThemeColor, { once: true });

	window.amclTheme = {
		toggle: toggleTheme
	};
})();
