const { chromium } = require("playwright-core");
const shots = process.env.SHOTS || ".";
const base = process.env.BASE || "http://127.0.0.1:8099";
(async () => {
  const b = await chromium.launch({ channel: "chrome" });
  const ctx = await b.newContext({ viewport: { width: 1000, height: 900 } });
  const p = await ctx.newPage(), errs = [];
  p.on("console", m => m.type() === "error" && errs.push(m.text()));
  p.on("pageerror", e => errs.push(e.message + " @ " + p.url() + " " + e.stack.split("\n").slice(1, 5).join(" ")));
  const wait = () => p.waitForTimeout(500);
  const step = async (name, fn) => { try { await fn(); await wait(); console.log("ok ", name); } catch (e) { console.log("FAIL", name, e.message.split("\n")[0]); await p.screenshot({ path: `${shots}/fail.png` }); await p.goto(base); } };
  const dlg = "#editor ";
  const save = () => p.click(dlg + "[data-form] button[type=submit]");
  const rows = () => p.locator("main table tbody tr").count();
  const expect = (c, m) => { if (!c) throw new Error(m); };
  const addIn = async (tab, fill) => { await p.goto(`${base}/settings?tab=${tab}`); await p.click("main button:has-text('+')"); await p.waitForSelector(dlg + "[data-form]"); await fill(); await save(); await wait(); expect(await rows() > 0, "no row: " + await p.locator("[data-sonner-toaster]").innerText()); };

  await p.goto(base);
  await step("add member", () => addIn("members", () => p.fill(dlg + "[name=name]", "דנה")));
  await step("add account", () => addIn("accounts", async () => { await p.fill(dlg + "[name=name]", "Bank"); await p.fill(dlg + "[name=opening]", "1000"); }));
  await step("add second account", () => addIn("accounts", () => p.fill(dlg + "[name=name]", "Savings")));
  await step("add card", () => addIn("cards", async () => { await p.fill(dlg + "[name=name]", "Visa"); await p.fill(dlg + "[name=bill_day]", "2"); }));
  await step("add category", () => addIn("categories", async () => { await p.fill(dlg + "[name=name_he]", "חיות"); await p.fill(dlg + "[name=name_en]", "Pets"); }));

  await p.goto(base);
  const addEntry = async (name, amount, kind) => { await p.click("[data-fab]"); await p.waitForSelector(dlg + "[data-form]"); if (kind) await p.selectOption(dlg + "[name=kind]", kind); await p.fill(dlg + "[name=name]", name); await p.fill(dlg + "[name=amount]", amount); if (kind === "transfer") { await p.selectOption(dlg + "[name=account_id]", "1"); await p.selectOption(dlg + "[name=to_account_id]", "2"); } await save(); await wait(); };
  await step("add income+expense+transfer", async () => { await addEntry("Salary", "9000", "income"); await addEntry("Food", "42"); await addEntry("Move", "100", "transfer"); expect(await rows() === 3, "rows " + await rows()); });
  await step("add recurring via tab", async () => { await p.click("[data-fab]"); await p.click(dlg + "[role=tab]:has-text('קבוע')"); await p.waitForSelector(dlg + "[name=freq]"); await p.fill(dlg + "[name=name]", "Rent"); await p.fill(dlg + "[name=amount]", "3000"); await save(); await wait(); expect(await rows() === 4, "rows " + await rows()); });
  await step("card bill from card row", async () => { await p.click("main li button:has-text('Visa')"); await p.waitForSelector(dlg + "[name=card_id]"); await p.fill(dlg + "[name=amount]", "500"); await save(); await wait(); expect((await p.locator("main li button:has-text('Visa')").innerText()).includes("500"), "no bill"); });
  for (const col of [0,1,2,3,4]) await step("sort column " + col, async () => { const h = p.locator("main thead th button").nth(col); await h.click(); await wait(); const a = await p.locator("main thead th").nth(col).getAttribute("aria-sort"); await h.click(); await wait(); const z = await p.locator("main thead th").nth(col).getAttribute("aria-sort"); expect(a && z && a !== z, `${a} ${z}`); });
  await step("search keeps focus", async () => { await p.goto(base); await p.locator("#search").pressSequentially("Ren", { delay: 60 }); await p.waitForTimeout(800); expect(await rows() === 1, "rows " + await rows()); expect(await p.evaluate(() => document.activeElement.id) === "search", "focus lost"); await p.fill("#search", ""); await wait(); });
  await step("filter kind", async () => { await p.selectOption("#filter-kind", "income"); await wait(); expect(await rows() === 1, "rows " + await rows()); await p.selectOption("#filter-kind", ""); });
  await step("filter member", async () => { await p.selectOption("#filter-member", "1"); await wait(); expect(await rows() === 0, "rows " + await rows()); await p.selectOption("#filter-member", ""); });
  await step("filter category", async () => { await p.selectOption("#filter-category", "-1"); await wait(); expect(await rows() === 0 || await rows() === 1, "x"); await p.selectOption("#filter-category", ""); });
  await step("stat card filters", async () => { await p.click("main a:has([data-slot=card]) >> nth=0"); await wait(); expect(await rows() === 1, "rows " + await rows()); await p.click("main a:has([data-slot=card]) >> nth=2"); await wait(); });
  await step("row click edits with confirm", async () => { await p.locator("main tbody tr", { hasText: "Food" }).locator("td").nth(0).click(); await p.waitForSelector(dlg + "[data-form]"); await p.fill(dlg + "[name=amount]", "50"); await save(); await p.click("#confirm button >> nth=-1"); await wait(); expect((await p.locator("main tbody").innerText()).includes("50.00"), "not saved"); });
  await step("delete with confirm", async () => { const n = await rows(); await p.locator("main tbody tr", { hasText: "Food" }).locator("[title='מחיקה']").click(); await p.click("#confirm button >> nth=-1"); await wait(); expect(await rows() === n - 1, "rows"); });
  await step("undo add", async () => { const n = await rows(); await addEntry("Oops", "1"); await p.click("[data-sonner-toast] [data-button] >> nth=-1"); await wait(); expect(await rows() === n, "rows " + await rows()); });
  await step("recurring occurrence scope", async () => {
    await p.locator("main tbody tr", { hasText: "Rent" }).locator("[title='עריכה']").click();
    await p.waitForSelector(dlg + "[name=apply_future]");
    expect(await p.locator(dlg + "#field-apply_future").getAttribute("data-state") === "unchecked", "default should be unchecked");
    await p.fill(dlg + "[name=amount]", "3100");
    await save(); await p.click("#confirm button >> nth=-1"); await wait();
    await p.click("[data-slide=next]"); await wait();
    expect((await p.locator("main tbody").innerText()).includes("3,000.00"), "future changed without checkbox");
    await p.goto(base); await wait();
    await p.locator("main tbody tr", { hasText: "Rent" }).locator("[title='עריכה']").click();
    await p.waitForSelector(dlg + "[name=apply_future]");
    await p.click(dlg + "label[for=field-apply_future]");
    await p.fill(dlg + "[name=amount]", "3200");
    await save(); await p.click("#confirm button >> nth=-1"); await wait();
    await p.click("[data-slide=next]"); await wait();
    expect((await p.locator("main tbody").innerText()).includes("3,200.00"), "future did not change");
    await p.goto(base); await wait();
  });
  await step("month arrows + picker + today", async () => { await p.click("[data-slide=next]"); await wait(); expect(p.url().includes("month="), p.url()); await p.click("text=החודש הנוכחי"); await wait(); await p.click("[data-slide=prev]"); await wait(); await p.fill("input[type=month]", "2027-03"); await wait(); expect((await p.locator("main h1").innerText()).includes("2027"), "picker"); });
  await step("keyboard n", async () => { await p.goto(base); await p.keyboard.press("n"); await p.waitForSelector(dlg + "[data-form]"); await p.click(dlg + "[data-cancel]"); });
  await step("answer to everything", async () => { await p.goto(base); await addEntry("Towel", "42"); expect((await p.locator("[data-sonner-toaster]").innerText()).includes("42"), await p.locator("[data-sonner-toaster]").innerText()); });
  await step("konami rain", async () => { await p.locator("main h1").click(); for (const k of "ArrowUp ArrowUp ArrowDown ArrowDown ArrowLeft ArrowRight ArrowLeft ArrowRight b a".split(" ")) await p.keyboard.press(k); expect(await p.locator(".particle").count() > 0, "no rain"); });
  await step("delete in use is explained", async () => { await p.goto(`${base}/settings?tab=cards`); await p.click("main [title='מחיקה'] >> nth=0"); await p.click("#confirm button >> nth=-1"); await wait(); });
  await step("chart click", async () => { await p.goto(base); await p.waitForTimeout(1500); const c = p.locator("canvas").first(); await c.scrollIntoViewIfNeeded(); const { width, height } = await c.boundingBox(); for (let x = 0.05; x < 0.95 && !p.url().includes("month="); x += 0.02) { await c.click({ position: { x: width * x, y: height * 0.82 } }); await p.waitForTimeout(100); } expect(p.url().includes("month="), "no navigation"); });
  for (const path of ["/year", "/forecast", "/recurring", "/settings?tab=cards", "/settings?tab=preferences"]) {
    await step("visit " + path, async () => { await p.goto(base + path); await wait(); await p.screenshot({ path: `${shots}/${path.replace(/\W/g, "") || "month"}.png`, fullPage: true }); });
    const n = await p.locator("main thead th button").count();
    if (n) await step("sort all " + path, async () => { for (let i = 0; i < n; i++) { await p.locator("main thead th button").nth(i).click(); await wait(); expect(await p.locator("main thead th").nth(i).getAttribute("aria-sort"), "no sort " + i); } });
  }
  await step("year row -> month", async () => { await p.goto(base + "/year"); await p.click("main tbody tr >> nth=0"); await wait(); expect(p.url().includes("month="), p.url()); });
  await step("live rates shown, no rates tab", async () => { await p.goto(base + "/settings?tab=preferences"); expect((await p.locator("main").innerText()).includes("1 USD ="), "no live rates"); expect(await p.locator("main [role=tab]:has-text('Exchange rates')").count() === 0, "rates tab still there"); });
  await step("preferences save", async () => { await p.goto(base + "/settings?tab=preferences"); await p.fill("[name=forecast_months]", "6"); await p.click("main button[type=submit]"); await p.click("#confirm button >> nth=-1"); await p.waitForTimeout(800); expect(await p.inputValue("[name=forecast_months]") === "6", "x"); });
  const submit = async () => { await save(); await p.click("#confirm button >> nth=-1"); await wait(); };
  await step("net worth assets and values", async () => {
    for (const [name, category] of [["Pension", "stocks"], ["Checking", "cash"]]) {
      await p.goto(base + "/networth/assets"); await p.click("main button:has-text('+')"); await p.waitForSelector(dlg + "[name=category]");
      await p.fill(dlg + "[name=name]", name); await p.selectOption(dlg + "[name=category]", category); await save(); await wait();
    }
    await p.click("main [data-action]"); await p.waitForSelector(dlg + "[name='1']");
    await p.fill(dlg + "[name='1']", "100000"); await p.fill(dlg + "[name='2']", "50000"); await submit();
    expect((await p.locator("main tbody").innerText()).includes("100,000.00"), "value not saved");
  });
  await step("manual holding", async () => {
    await p.goto(base + "/networth/holdings"); await p.click("main button:has-text('+')"); await p.waitForSelector(dlg + "[name=asset_id]");
    await p.selectOption(dlg + "[name=asset_id]", "1"); await p.fill(dlg + "[name=name]", "Fund"); await p.fill(dlg + "[name=quantity]", "10"); await p.fill(dlg + "[name=price]", "20000"); await save(); await wait();
    expect((await p.locator("main tbody").innerText()).includes("200,000.00"), "holding value");
  });
  await step("net worth goal and ranges", async () => {
    await p.goto(base + "/networth"); await p.click("[data-edit-goal]"); await p.waitForSelector(dlg + "[name=monthly_expense]");
    await p.fill(dlg + "[name=monthly_expense]", "1000"); await p.fill(dlg + "[name=monthly_saving]", "5000"); await submit();
    expect((await p.locator("[data-goal]").innerText()).includes("300,000.00"), "target");
    expect((await p.locator("[data-freedom-date]").innerText()).length > 0, "no date");
    await p.click("main nav a >> nth=2"); await wait(); expect(p.url().includes("range=goal"), p.url());
    expect(await p.locator("main canvas").count() === 3, "charts");
    await p.screenshot({ path: `${shots}/networth.png`, fullPage: true });
  });
  await step("sidebar collapse + cashflow group", async () => { const links = p.locator("[data-slot=sidebar] a"); expect(await links.count() === 8, "links " + await links.count()); await p.click("[data-sidebar-toggle]"); await wait(); expect(await p.locator("[data-slot=sidebar]").getAttribute("data-collapsible") === "icon", "not collapsed"); await p.click("[data-sidebar-toggle]"); await wait(); expect(await p.locator("[data-slot=sidebar]").getAttribute("data-collapsible") === "", "not expanded"); expect(await links.count() === 8, "links after expand"); const toggle = p.locator("[data-slot=collapsible-trigger]").first(); await toggle.click(); await wait(); expect(await p.locator("[data-slot=sidebar] a:visible").count() === 4, "cashflow not collapsed"); await p.click("[data-sidebar-toggle]"); await wait(); expect(await p.locator("[data-slot=sidebar] a:visible").count() === 8, "collapsed rail hides cashflow icons"); await p.click("[data-sidebar-toggle]"); await wait(); expect(await p.locator("[data-slot=sidebar] a:visible").count() === 4, "group state not remembered"); await toggle.click(); await wait(); });
  await step("nav links", async () => { for (let i = 0; i < 8; i++) { await p.locator("[data-slot=sidebar] a").nth(i).click(); await p.waitForLoadState(); } });
  await step("theme + lang, no raw keys", async () => { await p.goto(base); await p.click("[data-theme-toggle]"); await p.click("[data-theme-toggle]"); expect(await p.getAttribute("html", "data-theme") === "dark", "theme"); await p.click("[data-lang-toggle]"); await p.waitForTimeout(800); expect(await p.getAttribute("html", "dir") === "ltr", "lang"); for (const u of ["/", "/year", "/forecast", "/recurring", "/networth?range=goal", "/networth/assets", "/networth/holdings", "/settings"]) { await p.goto(base + u); const t = await p.locator("body").innerText(); const m = t.match(/\b(field|option|error|nav|tab|add|filter|action|stat|goal|range|chart|networth|warning)\.[a-z_]+/); expect(!m, u + " " + m); } await p.goto(base); await wait(); await p.screenshot({ path: `${shots}/home.png`, fullPage: true }); });
  await p.setViewportSize({ width: 390, height: 800 }); await p.goto(base); await wait(); await p.screenshot({ path: `${shots}/mobile.png` });
  await step("mobile sidebar overlay", async () => { await p.click("[data-sidebar-toggle]"); await wait(); const sheet = p.locator("[data-mobile=true]"); expect(await sheet.isVisible(), "no overlay"); await sheet.locator("a").nth(1).click(); await wait(); expect(p.url().includes("/year"), p.url()); expect(await sheet.count() === 0 || !(await sheet.isVisible()), "overlay stayed open"); });
  console.log("overflow", await p.evaluate(() => document.documentElement.scrollWidth - innerWidth), "errors", errs);
  await b.close();
})();
