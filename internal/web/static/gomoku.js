(() => {
  "use strict";
  const messages = JSON.parse(
      document.getElementById("browser-messages").dataset.messages,
    ),
    t = (k) => messages[k] || k;
  const preferenceKey = "gomoku:" + (document.body.dataset.user || "guest");
  let preferences = {};
  try { preferences = JSON.parse(localStorage.getItem(preferenceKey) || "{}") || {}; }
  catch { /* Storage can be unavailable or contain invalid data. */ }
  preferences = {
    style: preferences.style === "ox" ? "ox" : "stones",
    size: [9, 13, 15, 19].includes(preferences.size) ? preferences.size : 15,
  };
  const previewPositions = new WeakMap();
  function playerLabel(color) {
    if (color !== "b" && color !== "w") return t("Empty");
    return preferences.style === "ox"
      ? t(color === "b" ? "X" : "O")
      : t(color === "b" ? "Black" : "White");
  }
  function labelCell(cell) {
    const board = cell.closest(".board"),
      size = Math.sqrt(board.children.length),
      i = Number(cell.dataset.cell),
      coord = String.fromCharCode(65 + (i % size)) + (size - Math.floor(i / size));
    cell.title = coord + " · " + playerLabel(cell.dataset.stone);
    if (cell.classList.contains("winning")) cell.title += " · " + t("Winning line");
    cell.setAttribute("aria-label", cell.title);
  }
  function markWinningLine(root, state) {
    root.querySelectorAll(".cell.winning").forEach(cell => cell.classList.remove("winning"));
    for (const index of JSON.parse(state.dataset.winning) || []) {
      root.querySelector(`[data-cell="${index}"]`).classList.add("winning");
    }
  }
  function updatePlayerLabels() {
    document.querySelectorAll("[data-player-color]").forEach((label) => {
      const player = playerLabel(label.dataset.playerColor);
      label.textContent = label.dataset.playerMessage
        ? label.dataset.playerMessage.replace("%s", () => player)
        : player;
    });
    document.querySelectorAll("button[data-cell]").forEach(labelCell);
  }
  function applyStyle() {
    document.documentElement.dataset.pieceStyle = preferences.style;
    document.querySelectorAll("[data-board-style]").forEach((select) => {
      select.value = preferences.style;
    });
    document.querySelectorAll("[data-style-choice]").forEach(button => {
      button.setAttribute("aria-pressed", button.dataset.styleChoice === preferences.style);
    });
    document.querySelectorAll(".puzzle-branch").forEach(branch => markWinningLine(branch, branch));
    updatePlayerLabels();
    updatePuzzlePreviews();
  }
  // Overview thumbnails can trim empty margins without changing the playable board.
  function updatePuzzlePreviews() {
    document.querySelectorAll(".puzzle-card .preview").forEach((board) => {
      if (!previewPositions.has(board)) {
        const cells = [...board.children];
        previewPositions.set(board, { cells, size: Math.sqrt(cells.length) });
      }
      const { cells, size } = previewPositions.get(board);
      let visible = cells, count = size;
      if (preferences.style === "ox") {
        const occupied = cells.flatMap((cell, i) => cell.dataset.stone === "." ? [] : [i]);
        if (occupied.length) {
          const xs = occupied.map((i) => i % size), ys = occupied.map((i) => Math.floor(i / size)),
            left = Math.min(...xs), right = Math.max(...xs),
            top = Math.min(...ys), bottom = Math.max(...ys),
            needed = Math.max(right - left + 3, bottom - top + 3);
          count = [9, 13, 15, 19].find((n) => n >= needed && n <= size) || size;
          const x = Math.max(0, Math.min(size - count, Math.floor((left + right + 1 - count) / 2))),
            y = Math.max(0, Math.min(size - count, Math.floor((top + bottom + 1 - count) / 2)));
          visible = cells.filter((_, i) => i % size >= x && i % size < x + count && Math.floor(i / size) >= y && Math.floor(i / size) < y + count);
        }
      }
      board.classList.remove("size-9", "size-13", "size-15", "size-19");
      board.classList.add("size-" + count);
      board.replaceChildren(...visible);
    });
  }
  function savePreferences() {
    try { localStorage.setItem(preferenceKey, JSON.stringify(preferences)); }
    catch {
      const notice = document.querySelector("[data-preference-error]");
      if (notice) {
        notice.textContent = t("Preferences could not be saved in this browser.");
        notice.hidden = false;
      }
    }
  }
  let timer,
    controller,
    busy = false,
    pending = null,
    draft = false,
    failures = 0,
    stopped = false;
  const status = (text) => {
    const el = document.getElementById("connection-status");
    if (el) el.textContent = text;
  };
  // Keep the shared header and navigation mounted, as Chess does.
  function navigation() {
    document.querySelectorAll("a[href]").forEach((link) => {
      const raw = link.getAttribute("href"),
        target = new URL(link.href, location.href);
      if (
        !raw ||
        raw.startsWith("#") ||
        target.origin !== location.origin ||
        link.target ||
        link.hasAttribute("download") ||
        target.pathname.startsWith("/static/") ||
        !document.querySelector(".app-nav")
      )
        return;
      link.setAttribute("hx-get", target.pathname + target.search);
      link.setAttribute("hx-target", "#content");
      link.setAttribute("hx-select", "#content");
      link.setAttribute("hx-swap", "outerHTML show:window:top");
      link.setAttribute("hx-push-url", "true");
      link.setAttribute("hx-sync", "#content:replace");
    });
    const active = document.querySelector("#content")?.dataset.active;
    document.querySelectorAll(".app-nav [data-nav]").forEach((link) => {
      if (link.dataset.nav === active)
        link.setAttribute("aria-current", "page");
      else link.removeAttribute("aria-current");
    });
    htmx.process(document.querySelector("#content"));
    const nav = document.querySelector(".app-nav");
    if (nav) htmx.process(nav);
  }
  function install() {
    fireworks.stop();
    clearTimeout(timer);
    controller?.abort();
    controller = null;
    pending = null;
    busy = false;
    draft = false;
    failures = 0;
    stopped = false;
    applyStyle();
    const setup = document.getElementById("setup");
    if (setup) {
      if (setup.dataset.restoreSize === "true") {
        if (Number(setup.elements.size.value) !== preferences.size) {
          setup.elements.size.value = preferences.size;
          resize(setup, preferences.size);
          draft = false;
        }
        setup.dataset.restoreSize = "false";
      }
      const toggle = () => {
        const bot = setup.elements.opponent.value === "bot";
        setup
          .querySelectorAll("[data-guest-fields]")
          .forEach((panel) => (panel.hidden = bot));
        setup
          .querySelectorAll("[data-bot-fields]")
          .forEach((panel) => (panel.hidden = !bot));
        setup.elements.name.required = !bot;
        setup.elements.level.disabled = !bot;
      };
      const level = setup.elements.level;
      const showDifficulty = () => {
        const label = Array.from(level.list.options).find(
          (option) => option.value === level.value,
        ).label;
        document.querySelector("#setup-bot-difficulty").value = label;
        level.setAttribute("aria-valuetext", label);
      };
      level.addEventListener("input", showDifficulty);
      showDifficulty();
      toggle();
      setup.elements.opponent.addEventListener("change", toggle);
      setup.addEventListener("input", (e) => {
        if (e.target.matches("[data-board-style]")) return;
        draft = true;
      });
      setup.addEventListener("submit", () => {
        draft = false;
      });
    }
    navigation();
    updateBoard();
    if (document.getElementById("puzzle-form")?.dataset.solved === "true")
      fireworks.play();
    schedule();
  }
  function schedule() {
    clearTimeout(timer);
    const root = document.getElementById("match");
    if (!root || stopped) return;
    timer = setTimeout(
      poll,
      failures
        ? Math.min(30000, 1200 * 2 ** failures)
        : document.getElementById("game-state")?.dataset.canPlay === "true"
          ? 5000
          : 1200,
    );
  }
  function updateBoard() {
    const state = document.getElementById("game-state"),
      root = document.getElementById("match");
    if (!state || !root) return;
    const form = document.getElementById("move-form");
    form.elements.revision.value = state.dataset.revision;
    markWinningLine(root, state);
    root.querySelectorAll(".board .cell").forEach((el, i) => {
      const stone = state.dataset.cells[i];
      el.dataset.stone = stone;
      el.classList.toggle("last", Number(state.dataset.last) === i);
      el.disabled =
        busy ||
        pending !== null ||
        state.dataset.canPlay !== "true" ||
        stone !== ".";
      labelCell(el);
    });
    const menu = document.getElementById("game-menu");
    if (menu) {
      menu
        .querySelectorAll("input[name=revision]")
        .forEach((input) => (input.value = state.dataset.revision));
      menu.querySelector("[data-undo]").disabled =
        stopped || state.dataset.canUndo !== "true";
      menu.querySelector("[data-resign]").disabled =
        stopped ||
        state.dataset.result !== "" ||
        state.dataset.status === "pending";
      const archive = menu.querySelector("[data-archive]");
      if (archive) {
        const archived = state.dataset.archived === "true";
        archive.action =
          root.dataset.base + (archived ? "/resume" : "/archive");
        archive.querySelector("button").textContent = t(
          archived ? "Resume" : "Archive game",
        );
      }
    }
    const notice = state.querySelector("[data-undo-expiry]");
    if (notice?.dataset.undoExpiry) {
      const wait = Number(notice.dataset.undoExpiry) + 30000 - Date.now();
      if (wait <= 0) notice.remove();
      else setTimeout(() => notice.remove(), wait);
    }
  }
  function accept(html, changedLink) {
    const doc = new DOMParser().parseFromString(html, "text/html"),
      state = doc.getElementById("game-state"),
      current = document.getElementById("game-state");
    if (!state || !current) throw Error("state");
    if (state.dataset.id !== current.dataset.id) return;
    if (Number(state.dataset.revision) < Number(current.dataset.revision))
      return;
    // Preserve unsaved one-time links until navigation or explicit replacement.
    current.querySelectorAll("[data-link-kind]").forEach((label) => {
      const kind = label.dataset.linkKind;
      if (
        kind !== changedLink &&
        !state.querySelector('[data-link-kind="' + kind + '"]')
      )
        state.querySelector("#access-links")?.append(label.cloneNode(true));
    });
    const won =
      current.dataset.result === "" &&
      ["b", "w"].includes(state.dataset.result) &&
      state.dataset.result === state.dataset.color &&
      state.dataset.role !== "viewer";
    current.replaceWith(state);
    updatePlayerLabels();
    updateBoard();
    if (state.dataset.result === "") fireworks.stop();
    if (won) fireworks.play();
  }
  async function poll() {
    const root = document.getElementById("match");
    if (!root) return;
    if (document.hidden || busy || pending) {
      schedule();
      return;
    }
    controller = new AbortController();
    try {
      const res = await fetch(
        root.dataset.base +
          "/state?revision=" +
          encodeURIComponent(
            document.getElementById("game-state").dataset.revision,
          ),
        {
          headers: { "X-Gomoku-Request": "true" },
          cache: "no-store",
          signal: controller.signal,
        },
      );
      if (root !== document.getElementById("match")) return;
      if (res.status === 401) {
        location.reload();
        return;
      }
      if (res.status === 404) {
        stopped = true;
        document.getElementById("game-state").dataset.canPlay = "false";
        root
          .querySelectorAll("form button")
          .forEach((button) => (button.disabled = true));
        updateBoard();
      }
      if (res.status === 204) {
        failures = 0;
        status("");
        return;
      }
      if (!res.ok) {
        failures++;
        status(t("Connection interrupted. Reopen your link or reload."));
        return;
      }
      const html = await res.text();
      if (root !== document.getElementById("match")) return;
      accept(html);
      failures = 0;
      status("");
    } catch (e) {
      if (
        root === document.getElementById("match") &&
        e.name !== "AbortError"
      ) {
        failures++;
        status(t("Connection interrupted. Retrying…"));
      }
    } finally {
      if (root === document.getElementById("match")) schedule();
    }
  }
  async function send(url, data) {
    const root = document.getElementById("match");
    if (busy || !root) return;
    busy = true;
    clearTimeout(timer);
    controller?.abort();
    pending = { url, data };
    status(t("Sending request…"));
    document.getElementById("retry-request").hidden = true;
    updateBoard();
    try {
      const res = await fetch(url, {
        method: "POST",
        body: new URLSearchParams(data),
        headers: { "X-Gomoku-Request": "true" },
        cache: "no-store",
      });
      if (root !== document.getElementById("match")) return;
      if (res.status === 401) {
        location.reload();
        return;
      }
      if (!res.ok) {
        const error = await res.text();
        if (root !== document.getElementById("match")) return;
        pending = null;
        status(error.trim());
        busy = false;
        await poll();
        status(error.trim());
        return;
      }
      const html = await res.text();
      if (root !== document.getElementById("match")) return;
      accept(html, url.split("/").pop());
      pending = null;
      status("");
    } catch (e) {
      if (root !== document.getElementById("match")) return;
      status(
        t("The request may have arrived. Retry to check its saved result."),
      );
      document.getElementById("retry-request").hidden = false;
    } finally {
      if (root === document.getElementById("match")) {
        busy = false;
        updateBoard();
        schedule();
      }
    }
  }
  function resize(setup, n) {
    setup.elements.cells.value = ".".repeat(n * n);
    const board = setup.querySelector(".board");
    board.className = "board size-" + n;
    board.replaceChildren();
    for (let i = 0; i < n * n; i++) {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "cell";
      button.dataset.cell = i;
      button.dataset.stone = ".";
      button.disabled = setup.elements.editor.value !== "true";
      const coord = String.fromCharCode(65 + (i % n)) + (n - Math.floor(i / n));
      button.setAttribute("aria-label", coord + " · " + t("Empty"));
      button.title = button.getAttribute("aria-label");
      const stone = document.createElement("span");
      stone.className = "stone";
      stone.setAttribute("aria-hidden", "true");
      button.append(stone);
      board.append(button);
    }
    draft = true;
  }
  document.addEventListener("change", (e) => {
    if (e.target.matches("[data-board-style]")) {
      preferences.style = e.target.value === "ox" ? "ox" : "stones";
      applyStyle();
      savePreferences();
    }
    if (e.target.matches("[data-size]")) {
      const form = e.target.form;
      if (
        /[bw]/.test(form.elements.cells.value) &&
        !confirm(t("Changing the size clears the position. Continue?"))
      ) {
        e.target.value = Math.sqrt(form.elements.cells.value.length);
        return;
      }
      resize(form, Number(e.target.value));
      preferences.size = Number(e.target.value);
      savePreferences();
    }
  });
  function showBranch(root, active) {
    root.querySelectorAll(".puzzle-branch").forEach(branch => { branch.hidden = branch !== active; });
    root.querySelectorAll(".defenses button").forEach(button => {
      button.setAttribute("aria-pressed", button.getAttribute("aria-controls") === active.id);
    });
  }
  document.addEventListener("click", (e) => {
    const style = e.target.closest("[data-style-choice]");
    if (style) {
      preferences.style = style.dataset.styleChoice;
      applyStyle();
      savePreferences();
      return;
    }
    const defense = e.target.closest(".defenses button");
    if (defense && !busy) {
      showBranch(defense.closest("#puzzle-form"), document.getElementById(defense.getAttribute("aria-controls")));
      return;
    }
    const clear = e.target.closest("[data-clear]");
    if (clear) {
      const form = clear.form;
      resize(form, Number(form.elements.size.value));
      return;
    }
    if (e.target.closest("[data-select]")) e.target.select();
    if (e.target.closest("#retry-request") && pending) {
      send(pending.url, pending.data);
      return;
    }
    const cell = e.target.closest("button[data-cell]");
    if (!cell || cell.disabled) return;
    const form = cell.closest("form");
    if (form?.id === "setup" && form.elements.editor.value === "true") {
      const i = Number(cell.dataset.cell),
        paint = form.elements.paint.value,
        cells = form.elements.cells.value;
      form.elements.cells.value =
        cells.slice(0, i) + paint + cells.slice(i + 1);
      cell.dataset.stone = paint;
      labelCell(cell);
      draft = true;
      return;
    }
    if (form?.id === "move-form") {
      const data = new FormData(form);
      data.set("cell", cell.dataset.cell);
      data.set("request_id", crypto.randomUUID());
      form.closest("[popover]")?.hidePopover();
      send(form.action, data);
      return;
    }
    if (form?.matches(".puzzle-move")) {
      form.elements.cell.value = cell.dataset.cell;
      form.requestSubmit();
    }
  });
  document.addEventListener("keydown", (e) => {
    const cell = e.target.closest(".cell");
    if (!cell) return;
    const board = cell.closest(".board"),
      cells = [...board.querySelectorAll(".cell")],
      n = Math.sqrt(cells.length),
      i = cells.indexOf(cell),
      step = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -n, ArrowDown: n }[e.key];
    if (step !== undefined) {
      e.preventDefault();
      let j = i + step;
      while (j >= 0 && j < cells.length && cells[j].disabled)
        j += step;
      if (cells[j]) cells[j].focus();
    }
  });
  document.addEventListener("submit", (e) => {
    const form = e.target;
    if (form.matches(".puzzle-move")) {
      e.preventDefault();
      playPuzzle(form);
      return;
    }
    if (form.dataset.confirm && !confirm(form.dataset.confirm)) {
      e.preventDefault();
      return;
    }
    if (form.matches("[data-mutation]")) {
      e.preventDefault();
      if (busy || pending) return;
      const data = new FormData(form);
      data.set("request_id", crypto.randomUUID());
      form.closest("[popover]")?.hidePopover();
      send(form.action, data);
    }
  });
  async function playPuzzle(form) {
    if (busy) return;
    const root = document.getElementById("puzzle-form");
    const data = new FormData(form);
    busy = true;
    const requestController = new AbortController();
    controller = requestController;
    try {
      const response = await fetch(form.action, {
        method: "POST", body: new URLSearchParams(data),
        signal: requestController.signal,
      });
      if (document.getElementById("puzzle-form") !== root) return;
      if ([401,403].includes(response.status)) { location.reload(); return; }
      const page = new DOMParser().parseFromString(await response.text(), "text/html");
      if (document.getElementById("puzzle-form") !== root) return;
      const next = page.getElementById("puzzle-form");
      if (!next || ![200,422].includes(response.status)) throw new Error("puzzle response");
      const focus = document.activeElement?.closest(".puzzle-branch")?.id;
      const focusedCell = document.activeElement?.dataset.cell;
      // Retain every existing board and its buttons through ordinary moves.
      next.querySelectorAll(".puzzle-branch").forEach((branch) => {
        const previous = root.querySelector("#" + CSS.escape(branch.id) + " .board");
        const board = branch.querySelector(".board");
        if (!previous) return;
        const incoming = board.querySelectorAll(".cell");
        previous.querySelectorAll(".cell").forEach((cell,i) => {
          const update = incoming[i];
          for (const attr of ["data-stone","aria-label","title","class"])
            cell.setAttribute(attr,update.getAttribute(attr));
          cell.disabled = update.disabled;
        });
        board.replaceWith(previous);
      });
      const played = form.closest(".puzzle-branch");
      const branches = [...next.querySelectorAll(".puzzle-branch")];
      // A fork replaces the played board with its children at the same index.
      const previous = [...root.querySelectorAll(".puzzle-branch")];
      const current = branches[previous.indexOf(played)];
      const active = current.dataset.done === "true" ? branches.find(branch => branch.dataset.done !== "true") || current : current;
      showBranch(next, active);
      root.replaceWith(next);
      applyStyle();
      navigation();
      const target = focus && focusedCell && next.querySelector("#" + CSS.escape(focus) + ' [data-cell="' + focusedCell + '"]:not(:disabled)');
      (target || active.querySelector(".cell:not(:disabled)") || next.querySelector(".defenses [aria-pressed=true]"))?.focus({preventScroll:true});
      if (active.id !== played.id) next.querySelector(".defenses")?.scrollIntoView({block: "nearest"});
      if (next.dataset.solved === "true") fireworks.play();
    } catch (error) {
      if (error.name !== "AbortError" && document.getElementById("puzzle-form") === root) {
        let notice = root.querySelector("[data-puzzle-error]");
        if (!notice) { notice = document.createElement("p"); notice.dataset.puzzleError = ""; notice.className = "notice error"; notice.setAttribute("role","alert"); root.prepend(notice); }
        notice.textContent = t("Connection interrupted. Reopen your link or reload.");
      }
    } finally { if (controller === requestController) busy = false; }
  }
  function hasUnsavedPosition() {
    const setup = document.getElementById("setup");
    if (setup?.elements.editor.value === "true")
      return draft && /[bw]/.test(setup.elements.cells.value);
    return draft;
  }
  window.addEventListener("beforeunload", (e) => {
    if (hasUnsavedPosition() || pending) {
      e.preventDefault();
      e.returnValue = "";
    }
  });
  document.addEventListener("htmx:confirm", (e) => {
    if (
      (busy || pending) &&
      !confirm(t("Leave before the request result is known?"))
    ) {
      e.preventDefault();
      return;
    }
    if (hasUnsavedPosition() && !confirm(t("Leave this unsaved position?")))
      e.preventDefault();
  });
  document.addEventListener("htmx:beforeRequest", (e) => {
    if (e.detail.target?.id === "content")
      document
        .querySelectorAll(".game-menu:popover-open")
        .forEach((menu) => menu.hidePopover());
  });
  document.addEventListener("htmx:beforeSwap", (e) => {
    if (e.detail.target?.id !== "content") return;
    if ([401, 403].includes(e.detail.xhr.status)) {
      e.detail.shouldSwap = false;
      location.reload();
      return;
    }
    if (e.detail.xhr.status >= 400) {
      e.detail.shouldSwap = true;
      e.detail.isError = false;
    }
  });
  document.addEventListener("htmx:afterSwap", (e) => {
    if (e.target.id === "content" || e.detail.target?.id === "content")
      install();
  });
  window.addEventListener("popstate", () => location.reload());
  document.addEventListener("visibilitychange", () => {
    if (!document.hidden) schedule();
  });
  install();
})();
