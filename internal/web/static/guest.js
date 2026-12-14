// Remove capability fragments before any later browser code can observe them.
(() => {
  "use strict";
  if (location.pathname !== "/g") return;
  const token = location.hash.slice(1);
  history.replaceState(null, "", location.pathname);
  document.addEventListener(
    "DOMContentLoaded",
    () => {
      if (/^[a-f0-9]{64}$/.test(token)) {
        document.getElementById("guest-token").value = token;
        document.getElementById("guest-continue").disabled = false;
      } else document.getElementById("guest-missing").hidden = false;
    },
    { once: true },
  );
})();
