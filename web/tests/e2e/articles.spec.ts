import { test, expect } from "@playwright/test";

test("saves a link, keeps it after reload, and preserves invalid input", async ({
  page,
}) => {
  const articles: { url: string; status: string }[] = [];
  await page.route("**/api/sessions/me", (route) =>
    route.fulfill({ json: { id: 1, email: "user@example.com" } }),
  );
  await page.route("**/api/articles", async (route) => {
    if (route.request().method() === "POST") {
      const { url } = route.request().postDataJSON();
      if (!url.startsWith("http"))
        return route.fulfill({ status: 400, json: { error: "invalid url" } });
      articles.unshift({ url, status: "processing" });
      return route.fulfill({ status: 201, json: articles[0] });
    }
    return route.fulfill({ json: articles });
  });
  await page.goto("/");
  const input = page.getByLabel("Ссылка на статью");
  await input.fill("not-a-url");
  await page.getByRole("button", { name: "Сохранить" }).click();
  await expect(page.locator("#link-error")).toBeVisible();
  await expect(input).toHaveValue("not-a-url");
  await input.fill("http://example.com/article#part");
  await page.getByRole("button", { name: "Сохранить" }).click();
  await expect(page.getByText("example.com", { exact: true })).toBeVisible();
  await expect(page.getByText("Обрабатывается")).toBeVisible();
  await page.reload();
  await expect(page.getByText("example.com", { exact: true })).toBeVisible();
});

test("library is usable on mobile, tablet and desktop", async ({ page }) => {
  await page.route("**/api/sessions/me", (route) =>
    route.fulfill({ json: { id: 1, email: "user@example.com" } }),
  );
  await page.route("**/api/articles", (route) =>
    route.fulfill({
      json: [{ url: "https://example.com/article", status: "processing" }],
    }),
  );
  for (const [width, height] of [
    [375, 812],
    [768, 1024],
    [1440, 900],
  ]) {
    await page.setViewportSize({ width, height });
    await page.goto("/");
    await expect(page.getByLabel("Ссылка на статью")).toBeVisible();
    await expect(page.getByText("example.com", { exact: true })).toBeVisible();
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth),
    ).toBeLessThanOrEqual(width);
  }
});
