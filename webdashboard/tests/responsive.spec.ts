import { MOCK_EMPLOYEES } from "./mocks/mock-data";
import { expect, test } from "./worker-orchestrator";

test.describe("Responsive layout contracts", () => {
  test.beforeEach(async ({ authPage }) => {
    expect(authPage).toBeDefined();
  });

  const categoryOf = (testInfo: { project: { metadata?: { category?: string } } }) =>
    testInfo.project.metadata?.category;

  const isMobile = (testInfo: { project: { metadata?: { category?: string } } }) =>
    categoryOf(testInfo) === "mobile";

  const isDesktop = (testInfo: { project: { metadata?: { category?: string } } }) =>
    categoryOf(testInfo) === "desktop";

  const usesMobileChrome = (testInfo: { project: { metadata?: { category?: string }; use?: { viewport?: { width?: number } } } }) =>
    (testInfo.project.use?.viewport?.width ?? 0) < 1024;

  test("uses sidebar and topbar navigation across viewports", async ({ page }, testInfo) => {
    const topbar = page.getByTestId("topbar-container");
    const sidebar = page.getByTestId("sidebar-container");

    await expect(topbar).toBeVisible();
    if (usesMobileChrome(testInfo)) {
      await expect(sidebar).toBeHidden();
      await expect(page.getByTestId("topbar-mobile-menu-btn")).toBeVisible();
    } else {
      await expect(sidebar).toBeVisible();
    }
  });

  test("does not create horizontal page overflow", async ({ page }) => {
    await expect.poll(() => page.evaluate(() => ({
      clientWidth: document.documentElement.clientWidth,
      scrollWidth: document.documentElement.scrollWidth,
    }))).toEqual(expect.objectContaining({
      scrollWidth: expect.any(Number),
    }));

    const dimensions = await page.evaluate(() => ({
      clientWidth: document.documentElement.clientWidth,
      scrollWidth: document.documentElement.scrollWidth,
    }));
    expect(dimensions.scrollWidth).toBeLessThanOrEqual(dimensions.clientWidth);
  });

  test("keeps mobile navigation drawer within viewport", async ({ page }, testInfo) => {
    test.skip(!isMobile(testInfo), "Mobile drawer contract applies only to mobile viewport.");

    await page.getByTestId("topbar-mobile-menu-btn").click();
    const drawer = page.getByTestId("sidebar-mobile-drawer");
    await expect(drawer).toBeVisible();

    const drawerBox = await drawer.boundingBox();
    expect(drawerBox).not.toBeNull();
    expect(drawerBox!.width).toBeLessThanOrEqual(testInfo.project.use.viewport?.width ?? 430);
  });

  test("keeps primary touch controls at least 44px tall on mobile", async ({ page }, testInfo) => {
    test.skip(!isMobile(testInfo), "Touch targets are asserted at mobile boundary.");

    const controls = [
      page.getByTestId("topbar-mobile-menu-btn"),
      page.getByTestId("topbar-search-trigger-mobile"),
    ];

    for (const control of controls) {
      const box = await control.boundingBox();
      expect(box).not.toBeNull();
      expect(box!.width).toBeGreaterThanOrEqual(44);
      expect(box!.height).toBeGreaterThanOrEqual(44);
    }
  });

  test("scrolls employee page vertically while hovering the desktop list", async ({ page }, testInfo) => {
    test.skip(!isDesktop(testInfo), "Desktop table wheel scrolling contract.");

    const employees = Array.from({ length: 40 }, (_, index) => ({
      ...MOCK_EMPLOYEES[0],
      id: `scroll-employee-${index}`,
      employee_id_number: `SCROLL${index}`,
      full_name: `Scroll Employee ${index}`,
    }));
    await page.route(/\/api\/(?:v1\/)?employees\/?(?:\?|$)/, async (route) => {
      await route.fulfill({
        json: {
          data: employees,
          pagination: { total_count: employees.length, page: 1, page_size: 50, totalpages: 1 },
        },
      });
    });

    await page.goto("/employees");
    const firstRow = page.getByTestId("employees-row-0");
    const viewport = page.getByTestId("main-content-viewport");
    await expect(firstRow).toBeVisible();
    await expect.poll(() => viewport.evaluate((element) => element.scrollHeight - element.clientHeight)).toBeGreaterThan(500);
    await viewport.evaluate((element) => { element.scrollTop = 0; });
    await firstRow.hover();
    const before = await viewport.evaluate((element) => element.scrollTop);
    await page.mouse.wheel(0, 500);
    await expect.poll(() => viewport.evaluate((element) => element.scrollTop)).toBeGreaterThan(before + 100);

    await page.mouse.wheel(0, -500);
    await expect.poll(() => viewport.evaluate((element) => element.scrollTop)).toBeLessThanOrEqual(before);
  });

  test("keeps sidebar visible on desktop", async ({ page }, testInfo) => {
    test.skip(!isDesktop(testInfo), "Desktop sidebar contract applies at desktop boundary.");

    await page.goto("/employees");
    await expect(page.getByTestId("sidebar-container")).toBeVisible();
  });
});
