(() => {
  const root = document.documentElement;
  const reduced = matchMedia("(prefers-reduced-motion: reduce)");
  const darkScheme = matchMedia("(prefers-color-scheme: dark)");
  const $ = (s, el = document) => el.querySelector(s);
  const $$ = (s, el = document) => el.querySelectorAll(s);
  const messages = $("#messages").dataset;
  const effects = () => "effects" in document.body.dataset && !reduced.matches;
  const remember = (k, v) => (document.cookie = `${k}=${v}; path=/; max-age=31536000; samesite=strict`);

  function toast(text, undo) {
    const node = $("#toast-template").content.firstElementChild.cloneNode(true);
    $("[data-toast-text]", node).textContent = text;
    if (undo) {
      const b = $("[data-toast-undo]", node);
      b.hidden = false;
      b.onclick = () => { htmx.ajax("DELETE", undo, { swap: "none" }); node.remove(); };
    }
    // An open modal dialog covers the page, so its toasts must live inside it.
    ($("dialog[open]") || document.body).append($("#toasts"));
    $("#toasts").append(node);
    setTimeout(() => node.remove(), 4000);
  }

  function rain(glyphs, count = 40) {
    if (!effects()) return;
    for (let i = 0; i < count; i++) {
      const p = document.body.appendChild(document.createElement("span"));
      p.className = "particle";
      p.textContent = glyphs[i % glyphs.length];
      p.style.insetInlineStart = `${Math.random() * 98}%`;
      p.style.animationDelay = `${Math.random()}s`;
      p.addEventListener("animationend", () => p.remove());
    }
  }

  function countUp() {
    if (reduced.matches) return;
    for (const el of $$("[data-count]")) {
      const final = el.textContent, minor = Number(el.dataset.count), start = performance.now();
      const format = new Intl.NumberFormat("en-US", { minimumFractionDigits: 2, maximumFractionDigits: 2 });
      const step = (now) => {
        const p = Math.min((now - start) / 600, 1);
        const v = (minor / 100) * (1 - (1 - p) ** 3);
        el.textContent = p === 1 ? final : `${v < 0 ? "-" : ""}${el.dataset.symbol}${format.format(Math.abs(v))}`;
        if (p < 1) requestAnimationFrame(step);
      };
      requestAnimationFrame(step);
    }
  }

  // Canvas cannot resolve light-dark(), so let the browser compute it on a probe.
  function color(name) {
    const probe = document.body.appendChild(document.createElement("i"));
    probe.style.color = `var(${name})`;
    const value = getComputedStyle(probe).color;
    probe.remove();
    return value;
  }

  const palette = ["primary-strong", "chart-expense", "warn", "primary", "muted", "expense", "income", "line"];
  let charts = [];

  function drawCharts() {
    charts.forEach((c) => c.destroy());
    charts = [];
    Chart.defaults.font.family = getComputedStyle(document.body).fontFamily;
    Chart.defaults.color = color("--color-muted");
    const rtl = root.dir === "rtl";
    for (const canvas of $$("[data-chart]")) {
      const { type, labels, links, series } = JSON.parse(canvas.dataset.chart);
      const round = type === "doughnut";
      charts.push(new Chart(canvas, {
        type,
        data: {
          labels,
          datasets: series.map((s) => ({
            label: s.label,
            data: s.data,
            backgroundColor: round ? s.data.map((_, i) => color(`--color-${palette[i % palette.length]}`)) : color(s.color),
            borderRadius: round ? 0 : 8,
            borderWidth: 0,
          })),
        },
        options: {
          maintainAspectRatio: false,
          animation: reduced.matches ? false : { duration: 500 },
          scales: round ? {} : {
            x: { reverse: rtl, grid: { display: false } },
            y: { position: rtl ? "right" : "left", grid: { color: color("--color-line") } },
          },
          plugins: { legend: { rtl }, tooltip: { rtl } },
          onHover: (e, hit) => (e.native.target.style.cursor = hit.length && links?.length ? "pointer" : ""),
          onClick: (_, hit) => hit.length && links?.length && location.assign(links[hit[0].index]),
        },
      }));
    }
  }

  function celebrate() {
    const month = $("[data-month]");
    if (!month || Number(month.dataset.net) <= 0 || !effects()) return;
    const key = `celebrated-${month.dataset.id}`;
    if (localStorage.getItem(key)) return;
    localStorage.setItem(key, "1");
    rain(["🎉", "✨", "💚"], 30);
    dance();
  }

  function dance() {
    $$("[data-piggy]").forEach((p) => {
      p.classList.remove("dance");
      void p.getBoundingClientRect();
      p.classList.add("dance");
    });
  }

  // Show only the form fields that apply to the chosen kind.
  function adapt(form) {
    const kind = $("[name=kind]", form)?.value;
    if (!kind) return;
    $$("[data-show]", form).forEach((el) => {
      if (el.dataset.show) el.hidden = !el.dataset.show.split(" ").includes(kind);
    });
    const category = $("[name=category_id]", form);
    if (!category) return;
    for (const o of category.options) o.hidden = o.disabled = !!o.dataset.kind && o.dataset.kind !== kind;
    if (category.selectedOptions[0]?.disabled) category.value = "";
  }

  let clicks = 0;
  document.addEventListener("click", (e) => {
    const piggy = e.target.closest("[data-piggy]");
    if (piggy) {
      dance();
      if (++clicks === 7 && effects()) piggy.classList.add("cool");
      return;
    }
    const row = e.target.closest("tr[data-row]");
    if (row && !e.target.closest("a, button")) return $("[data-primary]", row)?.click();
    const b = e.target.closest("button");
    if (!b) return;
    if ("close" in b.dataset) b.closest("dialog").close();
    if (b.dataset.langToggle) { remember("lang", b.dataset.langToggle); location.reload(); }
    if ("themeToggle" in b.dataset) {
      const next = { auto: "light", light: "dark", dark: "auto" }[root.dataset.theme];
      root.dataset.theme = next;
      remember("theme", next);
      $("[data-theme-label]", b).textContent = b.getAttribute(`data-label-${next}`);
      drawCharts();
    }
  });

  document.addEventListener("change", (e) => e.target.name === "kind" && e.target.form?.matches("[data-form]") && adapt(e.target.form));

  let direction = "";
  document.addEventListener("click", (e) => (direction = e.target.closest("[data-slide]")?.dataset.slide ?? direction), true);

  const konami = "ArrowUp ArrowUp ArrowDown ArrowDown ArrowLeft ArrowRight ArrowLeft ArrowRight b a";
  let keys = [];
  document.addEventListener("keydown", (e) => {
    keys = [...keys, e.key].slice(-10);
    if (keys.join(" ") === konami) rain(["🪙", "💰"], 60);
    if (e.target.closest("input, select, textarea, dialog") || e.metaKey || e.ctrlKey || e.altKey) return;
    if (e.key === "n") { e.preventDefault(); $("[data-fab]").click(); }
    const forward = root.dir === "rtl" ? "ArrowLeft" : "ArrowRight";
    const back = root.dir === "rtl" ? "ArrowRight" : "ArrowLeft";
    if (e.key === forward) $('[data-slide="next"]')?.click();
    if (e.key === back) $('[data-slide="prev"]')?.click();
  });

  document.addEventListener("htmx:confirm", (e) => {
    if (!e.detail.question) return;
    e.preventDefault();
    const dialog = $("#confirm"), ok = $("[data-confirm-ok]", dialog);
    const deleting = e.detail.elt.hasAttribute("hx-delete");
    $("[data-confirm-question]", dialog).textContent = e.detail.question;
    ok.textContent = deleting ? messages.delete : messages.confirm;
    ok.className = `btn ${deleting ? "btn-danger" : "btn-primary"}`;
    dialog.returnValue = "";
    dialog.addEventListener("close", () => dialog.returnValue === "ok" && e.detail.issueRequest(true), { once: true });
    dialog.showModal();
  });

  document.addEventListener("htmx:beforeRequest", (e) => {
    const amount = e.detail.elt.matches("[data-form]") && $("[name=amount]", e.detail.elt);
    e.detail.elt.dataset.answer = amount && Number(amount.value) === 42 ? "1" : "";
  });

  document.addEventListener("htmx:afterRequest", (e) => {
    const { successful, xhr, elt } = e.detail;
    if (!successful) return toast(xhr.responseText.trim() || xhr.statusText);
    if (elt.dataset?.answer) toast(messages.answer);
  });

  // Every change reloads the current view, keeping filters and sorting.
  document.body.addEventListener("changed", (e) => {
    $$("dialog[open]").forEach((d) => d.close());
    toast(messages[e.detail.toast], e.detail.undo);
    htmx.ajax("GET", location.pathname + location.search, { target: "#view", select: "#view", swap: "outerHTML" });
  });

  document.addEventListener("htmx:afterSettle", (e) => {
    if (e.target.id === "editor-body") {
      const form = $("#editor-body [data-form]");
      if (form) adapt(form);
      if (!$("#editor").open) $("#editor").showModal();
      return;
    }
    drawCharts();
    if (direction) {
      $("[data-month]")?.classList.add("slide", `slide-${direction}`);
      countUp();
      direction = "";
    }
    celebrate();
  });

  darkScheme.addEventListener("change", drawCharts);
  countUp();
  document.fonts.ready.then(drawCharts);
  celebrate();
  const now = new Date();
  if (now.getMonth() === 11 && now.getDate() === 25) rain(["❄️"], 25);
})();
