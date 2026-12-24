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

test("updates a processing article and opens the saved version", async ({
  page,
}) => {
  let ready = false;
  await page.route("**/api/sessions/me", (route) =>
    route.fulfill({ json: { id: 1, email: "user@example.com" } }),
  );
  await page.route("**/api/articles", (route) =>
    route.fulfill({
      json: [
        {
          id: 1,
          url: "https://example.com/article",
          status: ready ? "ready" : "processing",
          title: ready ? "Saved title" : "",
        },
      ],
    }),
  );
  await page.route("**/api/articles/1", (route) =>
    route.fulfill({
      json: {
        id: 1,
        url: "https://example.com/article",
        status: "ready",
        title: "Saved title",
        content: "<p>Saved text</p>",
      },
    }),
  );
  await page.goto("/");
  await expect(page.getByText("Обрабатывается")).toBeVisible();
  ready = true;
  await expect(page.getByText("Saved title")).toBeVisible({ timeout: 15000 });
  await page.getByRole("link", { name: /Saved title/ }).click();
  await expect(page.getByText("Saved text")).toBeVisible();
  await expect(page.getByRole("link", { name: /оригинал/i })).toHaveAttribute(
    "href",
    "https://example.com/article",
  );
  await page.reload();
  await expect(page.getByText("Saved text")).toBeVisible();
});

test("reader rejects active markup and remains usable at each viewport", async ({
  page,
}) => {
  await page.route("**/api/articles/17", (route) =>
    route.fulfill({
      json: {
        id: 17,
        url: "https://example.com/article",
        status: "ready",
        title: "",
        content:
          '<p onclick="window.compromised = true">Safe text</p><script>window.compromised = true</script><img src=x onerror="window.compromised = true"><svg onload="window.compromised = true"></svg>',
      },
    }),
  );
  for (const [width, height] of [
    [375, 812],
    [768, 1024],
    [1440, 900],
  ]) {
    await page.setViewportSize({ width, height });
    await page.goto("/articles/17");
    await expect(
      page.getByRole("heading", { name: "example.com" }),
    ).toBeVisible();
    await expect(page.getByText("Safe text")).toBeVisible();
    await expect(
      page.locator(
        "article script, article img, article svg, article [onclick]",
      ),
    ).toHaveCount(0);
    expect(
      await page.evaluate(
        () => (window as unknown as { compromised?: boolean }).compromised,
      ),
    ).toBeUndefined();
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth),
    ).toBeLessThanOrEqual(width);
    await expect(page.getByRole("link", { name: /оригинал/i })).toHaveAttribute(
      "href",
      "https://example.com/article",
    );
  }
});
