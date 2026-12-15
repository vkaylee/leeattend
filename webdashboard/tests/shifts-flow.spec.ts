import { expect } from "@playwright/test";

import { test } from "./worker-orchestrator";

test.describe("Shifts Flow and Navigation", () => {
  test.beforeEach(async ({ authPage }) => {
    test.setTimeout(150000);
    // authPage fixture automatically logs in
    expect(authPage).toBeDefined();
  });

  test("draft summary uses preview API without saving and ignores an allowed window for required punches", async ({ page }) => {
    let saveRequests = 0;
    await page.route(/\/api\/v1\/shifts$/, async route => {
      if (route.request().method() === "POST") saveRequests += 1;
      await route.fallback();
    });
    await page.route(/\/api\/v1\/shifts\/preview$/, async route => {
      const body = route.request().postDataJSON() as { intervals: { break_punch_mode?: string; break_start?: string | null; break_end?: string | null }[] };
      const actual = body.intervals[0].break_punch_mode === "required";
      await route.fulfill({ json: {
        expected_punches: actual ? 4 : 2,
        total_duration_minutes: 540,
        total_break_minutes: actual ? null : 60,
        total_work_minutes: actual ? null : 480,
        intervals: [{ duration_minutes: 540, break_minutes: actual ? null : 60, work_minutes: actual ? null : 480, expected_punches: actual ? 4 : 2, break_label: actual ? "actual" : "scheduled" }],
      } });
    });
    await page.goto("/shifts/new");
    const summary = page.getByRole("region", { name: /Shift Summary|Tóm tắt ca làm việc/ });
    const punches = summary.locator("div").filter({ has: page.getByText(/Expected punches|Lần chấm công dự kiến/, { exact: true }) }).last();
    await expect(punches).toContainText("2");
    await page.locator('input[id$="-required"]').check();
    await expect(punches).toContainText("4");
    await expect(summary.getByText("—", { exact: true })).toHaveCount(2);
    await page.locator('input[id$="-allowed-window"]').check();
    await page.locator('input[id^="break-start-"]').fill("12:00");
    const previewRequest = page.waitForRequest(request => request.url().endsWith("/api/v1/shifts/preview") && request.postDataJSON().intervals[0].break_start === "12:00:00");
    await page.locator('input[id^="break-end-"]').fill("13:00");
    await previewRequest;
    await expect(punches).toContainText("4");
    await expect(summary.getByText("—", { exact: true })).toHaveCount(2);
    await page.locator('input[id$="-no-punch"]').check();
    await expect(punches).toContainText("2");
    expect(saveRequests).toBe(0);
  });

  test("should navigate to shifts list and to the dedicated create shift page", async ({ page }) => {
    // Navigate to /shifts
    await page.goto("/shifts");
    
    // Check that we can see the shifts directory list title
    await expect(page.getByTestId("shifts-title")).toBeVisible({ timeout: 10000 });

    // Find the Create Shift link/button
    const createButton = page.locator('a[href="/shifts/new"]');
    await expect(createButton).toBeVisible();

    // Click it to navigate
    await createButton.click();

    // Verify URL is now /shifts/new
    await expect(page).toHaveURL(/\/shifts\/new/);

    // Verify that the Shift Setup page is rendered
    const basicInfoHeading = page.locator('h3').first();
    await expect(basicInfoHeading).toBeVisible();

    // Fill in shift name
    const nameInput = page.locator('input[type="text"]').first();
    await expect(nameInput).toBeVisible();
    await nameInput.fill("E2E Test Shift Name");

    // Click Cancel to navigate back
    const cancelButton = page.getByTestId("shift-cancel-btn");
    await expect(cancelButton).toBeVisible();
    await cancelButton.click();

    // Verify we are back on the shifts list page
    await expect(page).toHaveURL(/\/shifts/);
  });
});
