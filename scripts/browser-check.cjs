const { chromium } = require("playwright");
const assert = require("node:assert/strict");
const { randomUUID } = require("node:crypto");
const base = process.env.BASE_URL || "http://127.0.0.1:8080";
(async () => {
  const browser = await chromium.launch({
    executablePath: process.env.CHROME_PATH,
    headless: true,
  });
  try {
    const page = await browser.newPage({
      viewport: { width: 1360, height: 950 },
    });
    const errors = [];
    page.on("pageerror", (error) => errors.push(error.message));
    await page.goto(base);
    await page.fill("#user", "test-" + randomUUID().slice(0, 8));
    await page.click("#switch button");
    await page.click("#create");
    await page.fill("#topup input", "500,25");
    await page.click("#topup button");
    await page.waitForFunction(() =>
      document.querySelector("#balance").textContent.includes("500,25"),
    );
    await page.fill("#order input[name=description]", "Термокружка");
    await page.fill("#order input[name=amount]", "450");
    await page.click("#order button");
    await page.waitForSelector(".FINISHED");
    await page.waitForFunction(() =>
      document.querySelector("#balance").textContent.includes("50,25"),
    );
    await page.click(".row");
    await page.waitForSelector("#details[open]");
    assert.match(await page.textContent("#info"), /Оплачен/);
    await page.click("#details button");
    await page.click("#order button");
    await page.waitForSelector(".CANCELLED");
    if (process.env.SCREENSHOT)
      await page.screenshot({ path: process.env.SCREENSHOT });
    await page.setViewportSize({ width: 375, height: 812 });
    assert(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    );
    await page.goto(base + "/swagger/");
    await page.waitForSelector(".opblock");
    assert.equal(await page.locator(".opblock").count(), 7);
    assert.equal(await page.locator(".errors-wrapper").count(), 0);
    assert.deepEqual(errors, []);
    console.log("OK: wallet, orders, details, mobile layout and Swagger");
  } finally {
    await browser.close();
  }
})().catch((err) => {
  console.error(err);
  process.exitCode = 1;
});
