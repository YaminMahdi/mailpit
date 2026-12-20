import { expect, test } from "@playwright/test";
import { clearMailbox, row, sendMessage } from "./helpers.js";

// Runs against an instance started with `--webroot /mailpit/`. The routing, API calls, static assets
// and websocket must all honour the prefix, which the Go tests cannot verify from the browser's side.

test.beforeEach(async ({ request }) => {
	await clearMailbox(request);
});

test("the UI works end to end under a webroot", async ({ page, request }) => {
	const failed = [];
	page.on("response", (r) => {
		if (r.status() >= 400) failed.push(`${r.status()} ${r.url()}`);
	});

	await page.goto("./");
	await expect(page.getByText("No messages in your mailbox")).toBeVisible();

	// live update proves the websocket connected on the prefixed path
	await sendMessage(request, { subject: "Under webroot", html: "<p>webroot body</p>" });
	const message = row(page, "Under webroot");
	await expect(message).toBeVisible();

	// client-side routing and the message API keep the prefix
	await message.click();
	await expect(page).toHaveURL(/\/mailpit\/view\/[^/]+$/);
	await expect(page.frameLocator("#preview-html").locator("p")).toHaveText("webroot body");

	// the raw source is loaded through a prefixed API URL inside an iframe
	await page.locator("#nav-raw-tab").click();
	await expect(page.frameLocator("#nav-raw iframe").locator("body")).toContainText("Under webroot");

	// a reload on a deep link must be served by the server under the prefix
	await page.reload();
	await expect(page.frameLocator("#preview-html").locator("p")).toHaveText("webroot body");

	expect(failed).toEqual([]);
});

test("live SMS capture and OTP copy under a webroot", async ({ page, request, context }) => {
	await context.grantPermissions(["clipboard-read", "clipboard-write"]);
	await page.goto("./");
	await expect(page.getByText("No messages in your mailbox")).toBeVisible();
	const res = await request.post("api/messages", {
		data: { to: "+15550100", from: "MyApp", message: "Verification code: 004321" },
	});
	expect(res.status()).toBe(201);
	const sms = row(page, "SMS · default");
	await expect(sms).toContainText("MyApp");
	await expect(sms).toContainText("To: +15550100");
	await sms.getByRole("button", { name: "Copy one-time code 004321" }).click();
	await expect(sms.getByRole("button", { name: "Copied 004321" })).toBeVisible();
	expect(await page.evaluate(() => navigator.clipboard.readText())).toBe("004321");
	await sms.getByRole("link", { name: "SMS", exact: true }).click();
	await expect(page).toHaveURL(/search\?q=tag%3ASMS/);
	await expect(sms.getByRole("button", { name: "Copy one-time code 004321" })).toBeVisible();
	expect((await (await request.get("api/v1/messages")).json()).unread).toBe(1);
});
