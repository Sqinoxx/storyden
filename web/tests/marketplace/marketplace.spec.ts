import {
  Browser,
  BrowserContextOptions,
  Page,
  expect,
  test,
} from "@playwright/test";

import { withAdminAccessKey } from "../access_key_admin_assignment";
import { ONE_PIXEL_PNG, registerUser, unique } from "../helpers";

async function setMarketplaceEnabled(enabled: boolean) {
  await withAdminAccessKey(async ({ adminSettingsUpdate }) => {
    await adminSettingsUpdate({ services: { market: { enabled } } });
  });
}

// A fresh instance shows the onboarding checklist over the page content and it
// appears only once the client has loaded, so wait for that before dismissing.
async function clearOverlays(page: Page) {
  await page.waitForLoadState("networkidle");
  for (const name of [
    "Skip",
    "Hide this message",
    "Close navigation sidebar",
  ]) {
    const button = page.getByRole("button", { name });
    if (await button.isVisible({ timeout: 1500 }).catch(() => false)) {
      await button.click();
    }
  }
}

// The push notification prompt opens as a modal after creating a listing or
// sending an offer, which hides the rest of the page from role queries.
async function newContext(browser: Browser, options?: BrowserContextOptions) {
  const context = await browser.newContext(options);
  await context.addInitScript(() => {
    for (const reason of ["listing_create", "listing_offer"]) {
      window.localStorage.setItem(`storyden:push-prompt:${reason}`, "seen");
    }
  });
  return context;
}

async function setPhone(page: Page, phone: string) {
  await page.goto("/settings?tab=phone");
  await clearOverlays(page);
  const input = page.locator('form#phone input[name="phone"]');
  await input.fill(phone);
  await page
    .locator("form#phone")
    .getByRole("button", { name: "Save" })
    .click();
  await expect(page.getByText("Phone number saved")).toBeVisible({
    timeout: 10000,
  });
}

async function chooseChip(page: Page, group: string, option: string) {
  await page
    .getByRole("radiogroup", { name: group })
    .getByText(option, { exact: true })
    .click();
  await expect(
    page
      .getByRole("radiogroup", { name: group })
      .getByRole("radio", { name: option }),
  ).toBeChecked();
}

async function createFixedPriceListing(
  page: Page,
  title: string,
  price: number,
  description = "Wie neu.",
) {
  await page.goto("/flohmarkt/new");
  await clearOverlays(page);
  await expect(page.getByText("Take or choose photos")).toBeVisible();
  await page.locator('input[name="title"]').fill(title);
  await chooseChip(page, "Price type", "Fixed price");
  await chooseChip(page, "Condition", "Like new");
  await page.locator('input[name="price"]').fill(String(price));
  await page.locator('select[name="category"]').selectOption("instruments");
  await page.locator('textarea[name="description"]').fill(description);
  await page.getByRole("button", { name: "Publish listing" }).click();
  await expect(page).toHaveURL(/\/flohmarkt\/[a-z0-9]+-/, { timeout: 15000 });
  return new URL(page.url()).pathname;
}

async function createListingViaAPI(page: Page, title: string) {
  const response = await page.request.post(
    `${process.env["PUBLIC_API_ADDRESS"]}/api/listings`,
    {
      data: {
        title,
        price: 6000,
        price_type: "negotiable",
        condition: "like_new",
        category: "instruments",
      },
    },
  );
  expect(response.ok(), await response.text()).toBe(true);
  return (await response.json()).slug as string;
}

const PANEL_VIEWPORT = { width: 1400, height: 1000 };

const panelOf = (page: Page) => page.getByTestId("listing-panel");

const cardOf = (page: Page, slug: string) =>
  page.locator(`[data-testid="listing-card"][data-glide="${slug}"]`);

async function openInPanel(page: Page, slug: string) {
  await cardOf(page, slug).locator("a[data-focus-ring]").click();
  await expect(page).toHaveURL(new RegExp(`listing=${slug}`));
  await expect(panelOf(page)).toBeVisible();
  await page.waitForTimeout(500);
}

async function openMarketplace(page: Page) {
  await page.goto("/flohmarkt");
  await clearOverlays(page);
  await expect(page.getByTestId("listing-card").first()).toBeVisible();
}

async function followLink(page: Page, href: string) {
  await page.evaluate(
    (to) =>
      (
        window as unknown as {
          next: { router: { push(href: string): void } };
        }
      ).next.router.push(to),
    href,
  );
}

async function slugsInView(page: Page) {
  return page.getByTestId("listing-card").evaluateAll((cards) =>
    cards
      .filter((card) => {
        const { top, bottom } = card
          .querySelector("a[data-focus-ring]")!
          .getBoundingClientRect();
        return top > 200 && bottom < window.innerHeight - 20;
      })
      .map((card) => (card as HTMLElement).dataset["glide"]!),
  );
}

test.describe("Flea market", () => {
  test.describe.configure({ mode: "serial" });

  test("hidden from members while in beta", async ({ page }) => {
    await setMarketplaceEnabled(false);

    await registerUser(page, unique("member"));
    await page.getByRole("button", { name: "Open navigation sidebar" }).click();
    await expect(
      page.getByRole("link", { name: "Latest posts" }),
    ).toBeVisible();
    await expect(page.getByRole("link", { name: /Flea market/ })).toHaveCount(
      0,
    );

    const response = await page.goto("/flohmarkt");
    expect(response?.status()).toBe(404);
  });

  test("listing, offer and WhatsApp contact", async ({ browser }) => {
    await setMarketplaceEnabled(true);

    const sellerContext = await newContext(browser);
    const buyerContext = await newContext(browser);
    let page = await sellerContext.newPage();

    const seller = unique("seller");
    const buyer = unique("buyer");
    const title = unique("Stethoskop Littmann");

    await registerUser(page, seller);

    await page.getByRole("button", { name: "Open navigation sidebar" }).click();
    await page.getByRole("link", { name: "Flea market" }).first().click();
    await expect(page).toHaveURL(/\/flohmarkt/);
    await clearOverlays(page);

    await page.getByRole("link", { name: "New listing" }).first().click();
    await expect(page).toHaveURL("/flohmarkt/new");
    await expect(page.getByTestId("phone-required")).toBeVisible();

    await page.getByTestId("phone-required").getByRole("link").click();
    await expect(page).toHaveURL(/\/settings\?tab=phone&returnTo=/);
    await page.locator('form#phone input[name="phone"]').fill("0664 1112233");
    await page
      .locator("form#phone")
      .getByRole("button", { name: "Save" })
      .click();
    await expect(page).toHaveURL("/flohmarkt/new");

    await clearOverlays(page);
    await page.getByTestId("listing-image-input").setInputFiles({
      name: "stethoskop.png",
      mimeType: "image/png",
      buffer: ONE_PIXEL_PNG,
    });
    await expect(page.getByTestId("listing-image")).toHaveCount(1, {
      timeout: 15000,
    });

    await page.locator('input[name="title"]').fill(title);
    await chooseChip(page, "Price type", "Negotiable");
    await page.locator('input[name="price"]').fill("45");
    await page.locator('select[name="category"]').selectOption("instruments");
    await page.locator('textarea[name="description"]').fill("Kaum benutzt.");
    await expect(page.getByTestId("listing-visibility")).toContainText(
      "90 days",
    );
    await page.getByRole("button", { name: "Publish listing" }).click();

    await expect(page).toHaveURL(/\/flohmarkt\/[a-z0-9]+-/, { timeout: 15000 });
    const listingURL = new URL(page.url()).pathname;
    await expect(page.getByRole("heading", { name: title })).toBeVisible();
    await expect(page.getByTestId("listing-price")).toContainText("45");
    await expect(page.getByTestId("listing-price")).toContainText("VB");

    const sellerPage = page;
    page = await buyerContext.newPage();

    await registerUser(page, buyer);
    await setPhone(page, "+49 151 99887766");

    await page.goto("/flohmarkt");

    await clearOverlays(page);
    await page.getByRole("searchbox").fill(title);
    await page.getByRole("searchbox").press("Enter");
    const card = page.getByTestId("listing-card").filter({ hasText: title });
    await expect(card).toBeVisible({ timeout: 10000 });
    await card.getByRole("link", { name: title }).last().click();
    await page
      .getByTestId("listing-panel")
      .getByRole("link", { name: "Open full page" })
      .click();
    await expect(page).toHaveURL(listingURL);

    await expect(
      page.getByRole("link", { name: "Chat on WhatsApp" }),
    ).toHaveCount(0);

    await page.locator('input[name="amount"]').fill("40");
    await page.locator('input[name="message"]').fill("Abholung am Freitag?");
    await page.getByRole("button", { name: "Send offer" }).click();

    const whatsapp = page
      .getByTestId("listing-contact")
      .getByRole("link", { name: "Chat on WhatsApp" });
    await expect(whatsapp).toBeVisible({ timeout: 10000 });
    await expect(whatsapp).toHaveAttribute(
      "href",
      /^https:\/\/wa\.me\/496641112233\?text=/,
    );
    await expect(page.getByTestId("contact-phone")).toHaveText("+496641112233");

    await page.reload();
    await expect(page.locator('input[name="amount"]')).toHaveValue("40");
    await expect(page.locator('input[name="message"]')).toHaveValue(
      "Abholung am Freitag?",
    );
    await expect(whatsapp).toBeVisible({ timeout: 10000 });
    const href = decodeURIComponent(
      (await whatsapp.getAttribute("href")) ?? "",
    );
    expect(href).toMatch(/€\s40\b/);

    page = sellerPage;
    await page.goto(listingURL);
    await clearOverlays(page);
    const offers = page.getByTestId("listing-offers");
    await expect(offers).toContainText("Abholung am Freitag?", {
      timeout: 10000,
    });
    await expect(
      offers.getByRole("link", { name: "Chat on WhatsApp" }),
    ).toHaveAttribute("href", /^https:\/\/wa\.me\/4915199887766\?text=/);

    await sellerContext.close();
    await buyerContext.close();
  });

  test("giving away: interest instead of an offer", async ({ browser }) => {
    await setMarketplaceEnabled(true);

    const sellerContext = await newContext(browser);
    const buyerContext = await newContext(browser);
    let page = await sellerContext.newPage();

    const title = unique("Kittel Größe M");

    await registerUser(page, unique("giver"));
    await setPhone(page, "0664 2223344");

    await page.goto("/flohmarkt/new");
    await clearOverlays(page);
    await page.locator('input[name="title"]').fill(title);
    await chooseChip(page, "Price type", "Free");
    await expect(page.locator('input[name="price"]')).toHaveCount(0);
    await page.locator('select[name="category"]').selectOption("clothing");
    await page.getByRole("button", { name: "Publish listing" }).click();

    await expect(page).toHaveURL(/\/flohmarkt\/[a-z0-9]+-/, { timeout: 15000 });
    const listingURL = new URL(page.url()).pathname;
    await expect(page.getByTestId("listing-price")).toHaveText("Free");
    await expect(page.getByTestId("listing-offers")).toContainText(
      "Nobody has expressed interest yet.",
    );

    const sellerPage = page;
    page = await buyerContext.newPage();

    await registerUser(page, unique("taker"));
    await setPhone(page, "+49 151 55544433");

    await page.goto(listingURL);
    await clearOverlays(page);
    await expect(
      page.getByRole("heading", { name: "Express interest" }),
    ).toBeVisible();
    await expect(page.locator('input[name="amount"]')).toHaveCount(0);
    await page.locator('input[name="message"]').fill("Hole ihn morgen ab.");
    await page.getByRole("button", { name: "I'm interested" }).click();

    const whatsapp = page
      .getByTestId("listing-contact")
      .getByRole("link", { name: "Chat on WhatsApp" });
    await expect(whatsapp).toBeVisible({ timeout: 10000 });
    const href = decodeURIComponent(
      (await whatsapp.getAttribute("href")) ?? "",
    );
    expect(href).toContain("I'm interested");
    expect(href).not.toContain("€");
    await expect(
      page.getByRole("button", { name: "Update message" }),
    ).toBeVisible();

    page = sellerPage;
    await page.reload();
    const interests = page.getByTestId("listing-offers");
    await expect(interests.getByRole("heading")).toHaveText("Interested");
    await expect(interests).toContainText("Hole ihn morgen ab.", {
      timeout: 10000,
    });
    await expect(interests).not.toContainText("€");

    await sellerContext.close();
    await buyerContext.close();
  });

  test("mobile layout", async ({ browser }) => {
    await setMarketplaceEnabled(true);

    const context = await newContext(browser, {
      viewport: { width: 390, height: 844 },
    });
    const page = await context.newPage();
    const title = unique("Lupenbrille Zeiss");

    await registerUser(page, unique("mobile"));
    await setPhone(page, "0664 3334455");

    const listingURL = await createFixedPriceListing(
      page,
      title,
      120,
      "Wie neu, kaum benutzt. ".repeat(60),
    );

    const status = page.getByRole("radiogroup", { name: "Status" });
    await expect(status).toBeVisible();
    const statusBox = await status.boundingBox();
    const descriptionBox = await page
      .getByRole("heading", { name: "Description" })
      .boundingBox();
    expect(statusBox!.y).toBeLessThan(descriptionBox?.y ?? Infinity);
    await chooseChip(page, "Status", "Reserved");
    await expect(page.getByText("Status updated")).toBeVisible();

    await page.goto("/flohmarkt");
    await clearOverlays(page);

    await expect(
      page.getByRole("combobox", { name: "Condition" }),
    ).toBeHidden();
    await page.getByRole("button", { name: "Filters" }).click();
    const sheet = page.getByRole("dialog");
    await expect(sheet).toBeVisible();
    await sheet
      .getByRole("radiogroup", { name: "Condition" })
      .getByText("Like new", { exact: true })
      .click();
    await expect(page).toHaveURL(/condition=like_new/);
    await sheet.getByRole("button", { name: /^Show \d+ listings$/ }).click();
    await expect(sheet).toBeHidden();

    await page
      .getByRole("button", { name: "Instrumente & Ausrüstung" })
      .click();
    await expect(page).toHaveURL(/category=instruments/);

    const card = page.getByTestId("listing-card").first();
    await expect(card).toBeVisible({ timeout: 10000 });
    await context.close();

    const buyerContext = await newContext(browser, {
      viewport: { width: 390, height: 844 },
    });
    const buyerPage = await buyerContext.newPage();
    await registerUser(buyerPage, unique("mobilebuyer"));
    await setPhone(buyerPage, "+49 151 12121212");
    await buyerPage.goto(listingURL);
    await clearOverlays(buyerPage);

    const bar = buyerPage.getByTestId("listing-offer-bar");
    await expect(bar).toHaveAttribute("aria-hidden", "true");
    await buyerPage.mouse.move(195, 500);
    await buyerPage.mouse.wheel(0, 1200);
    await expect(bar).toHaveAttribute("aria-hidden", "false");
    await buyerPage.mouse.wheel(0, -2400);

    await buyerPage
      .getByRole("button", { name: "Make an offer" })
      .first()
      .click();
    const offerSheet = buyerPage.getByRole("dialog");
    await expect(offerSheet).toBeVisible();
    await offerSheet.locator('input[name="amount"]').fill("100");
    await offerSheet.getByRole("button", { name: "Send offer" }).click();
    await expect(offerSheet).toBeHidden({ timeout: 10000 });
    await expect(
      buyerPage
        .getByTestId("listing-contact")
        .getByRole("link", { name: "Chat on WhatsApp" }),
    ).toBeVisible({ timeout: 10000 });
    await expect(
      buyerPage.getByRole("button", { name: "Change offer" }).first(),
    ).toBeVisible();

    await buyerContext.close();
  });

  test("going back shows the listings without fading in again", async ({
    browser,
  }) => {
    await setMarketplaceEnabled(true);

    const context = await newContext(browser, {
      viewport: { width: 390, height: 844 },
      hasTouch: true,
      isMobile: true,
    });
    const page = await context.newPage();
    const title = unique("Otoskop");

    await registerUser(page, unique("seller"));
    await setPhone(page, "+49 151 99887766");
    const listingURL = await createFixedPriceListing(page, title, 20);

    await page.goto("/flohmarkt");
    await clearOverlays(page);
    const card = page.getByTestId("listing-card").filter({ hasText: title });
    await expect(card).toBeVisible({ timeout: 10000 });
    await card.getByRole("link", { name: title }).last().click();
    await expect(page).toHaveURL(listingURL);
    await expect(page.getByRole("heading", { name: title })).toBeVisible();

    const frames = await page.evaluate(
      () =>
        new Promise<{ at: number; opacity: number | null }[]>((resolve) => {
          const frames: { at: number; opacity: number | null }[] = [];
          window.addEventListener(
            "popstate",
            () => {
              const start = performance.now();
              const sample = () => {
                const at = performance.now() - start;
                let node: Element | null = document.querySelector(
                  '[data-testid="listing-card"]',
                );
                let opacity: number | null = node ? 1 : null;
                while (node && opacity !== null) {
                  opacity *= Number(getComputedStyle(node).opacity);
                  node = node.parentElement;
                }
                frames.push({ at: Math.round(at), opacity });
                if (at < 1200) requestAnimationFrame(sample);
                else resolve(frames);
              };
              requestAnimationFrame(sample);
            },
            { once: true },
          );
          window.history.back();
        }),
    );

    await expect(page).toHaveURL("/flohmarkt");
    const shown = frames.filter((f) => f.opacity !== null);
    expect(shown.length).toBeGreaterThan(0);
    expect(
      shown.filter((f) => f.opacity !== 1),
      JSON.stringify(frames.slice(0, 40)),
    ).toEqual([]);

    await context.close();
  });

  test("wide screens open listings beside the list", async ({ browser }) => {
    await setMarketplaceEnabled(true);

    const context = await newContext(browser, {
      viewport: { width: 1920, height: 1000 },
    });
    const page = await context.newPage();
    const firstTitle = unique("Artikulator");
    const secondTitle = unique("Phantomkopf");

    await registerUser(page, unique("panelseller"));
    await setPhone(page, "0664 5556677");
    const firstURL = await createFixedPriceListing(page, firstTitle, 30);
    const secondURL = await createFixedPriceListing(page, secondTitle, 60);

    await page.goto("/flohmarkt");
    await clearOverlays(page);

    const cardFor = (title: string) =>
      page.getByTestId("listing-card").filter({ hasText: title });
    const open = (title: string) =>
      cardFor(title).getByRole("link", { name: title }).last().click();
    const panel = page.getByTestId("listing-panel");
    const slugOf = (url: string) => url.replace("/flohmarkt/", "");
    const settle = () => page.waitForTimeout(500);

    await expect(cardFor(firstTitle)).toBeVisible({ timeout: 10000 });
    await settle();
    const before = (await cardFor(firstTitle).boundingBox())!;

    await open(firstTitle);
    await expect(page).toHaveURL(`/flohmarkt?listing=${slugOf(firstURL)}`);
    await expect(panel.getByRole("heading", { name: firstTitle })).toBeVisible();
    await settle();

    const beside = (await cardFor(firstTitle).boundingBox())!;
    const panelBox = (await panel.boundingBox())!;
    expect(Math.abs(beside.y - before.y)).toBeLessThan(2);
    expect(beside.x + beside.width).toBeLessThan(panelBox.x);
    expect(panelBox.x + panelBox.width).toBeLessThan(1920);

    await open(secondTitle);
    await expect(page).toHaveURL(`/flohmarkt?listing=${slugOf(secondURL)}`);
    await expect(
      panel.getByRole("heading", { name: secondTitle }),
    ).toBeVisible();
    await expect(panel.getByRole("heading", { name: firstTitle })).toHaveCount(
      0,
    );

    await page
      .getByRole("button", { name: "Instrumente & Ausrüstung" })
      .click();
    await expect(page).toHaveURL(/category=instruments/);
    await expect(
      panel.getByRole("heading", { name: secondTitle }),
    ).toBeVisible();

    await page.goBack();
    await expect(page).toHaveURL("/flohmarkt");
    await expect(panel).toHaveCount(0);

    await open(firstTitle);
    await expect(panel).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(panel).toHaveCount(0);
    await expect(page).toHaveURL("/flohmarkt");

    await open(firstTitle);
    await panel.getByRole("button", { name: "Delete" }).click();
    await panel.getByRole("button", { name: "Hold to delete" }).hover();
    await page.mouse.down();
    await expect(panel).toHaveCount(0, { timeout: 10000 });
    await page.mouse.up();
    await expect(cardFor(firstTitle)).toHaveCount(0);
    await expect(cardFor(secondTitle)).toBeVisible();
    await expect(page).toHaveURL("/flohmarkt");

    await open(secondTitle);
    await page.reload();
    await expect(
      panel.getByRole("heading", { name: secondTitle }),
    ).toBeVisible();

    await page.setViewportSize({ width: 1000, height: 800 });
    await expect(page).toHaveURL(secondURL);
    await expect(panel).toHaveCount(0);

    await context.close();
  });

  test("panel keeps history and scroll position", async ({ browser }) => {
    await setMarketplaceEnabled(true);

    const context = await newContext(browser, { viewport: PANEL_VIEWPORT });
    const page = await context.newPage();
    const scrollY = () => page.evaluate(() => Math.round(window.scrollY));

    await registerUser(page, unique("panelhistory"));
    await setPhone(page, "0664 5556677");
    const slugs: string[] = [];
    for (let i = 0; i < 16; i++) {
      slugs.push(await createListingViaAPI(page, unique(`Artikel ${i}`)));
    }
    const newest = slugs.at(-1)!;
    const other = slugs.at(-2)!;

    await page.goto("/settings");
    await openMarketplace(page);
    await openInPanel(page, newest);
    await page.keyboard.press("Escape");
    await expect(panelOf(page)).toHaveCount(0);
    await expect(page).toHaveURL("/flohmarkt");
    await page.goBack();
    await expect(page).toHaveURL(/\/settings/);

    await openMarketplace(page);
    await openInPanel(page, newest);
    await page
      .getByRole("button", { name: "Instrumente & Ausrüstung" })
      .click();
    await expect(page).toHaveURL(/category=instruments/);
    await panelOf(page).getByRole("button", { name: "Close" }).click();
    await expect(panelOf(page)).toHaveCount(0);
    await expect(page).toHaveURL("/flohmarkt?category=instruments");

    await openMarketplace(page);
    await openInPanel(page, newest);
    await followLink(page, "/flohmarkt");
    await expect(panelOf(page)).toHaveCount(0);
    await openInPanel(page, other);
    await page.goBack();
    await expect(page).toHaveURL("/flohmarkt");
    await expect(panelOf(page)).toHaveCount(0);

    await openInPanel(page, newest);
    await page.getByRole("button", { name: "Account menu" }).click();
    const menu = page.getByRole("menu").first();
    await expect(menu).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(menu).toBeHidden();
    await page.waitForTimeout(500);
    await expect(panelOf(page)).toBeVisible();

    await openMarketplace(page);
    await page.evaluate(() => window.scrollTo(0, 700));
    await page.waitForTimeout(300);
    const [first] = await slugsInView(page);
    await openInPanel(page, first!);
    const second = (await slugsInView(page)).find((s) => s !== first);
    await openInPanel(page, second!);
    const before = await scrollY();
    expect(before).toBeGreaterThan(200);
    await panelOf(page).getByRole("link", { name: "Open full page" }).click();
    await expect(page).toHaveURL(`/flohmarkt/${second}`);
    await expect(page.getByTestId("listing-price")).toBeVisible();
    await page.waitForTimeout(250);
    await page.goBack();
    await expect(panelOf(page)).toBeVisible();
    await expect.poll(scrollY).toBe(before);

    await page.goBack();
    await expect(panelOf(page)).toHaveCount(0);
    await page.waitForTimeout(500);
    expect(await scrollY()).toBeGreaterThan(200);
    await followLink(page, "/settings");
    await expect(page).toHaveURL(/\/settings/);
    await expect(page.getByTestId("listing-card")).toHaveCount(0);
    await followLink(page, "/flohmarkt");
    await expect(page.getByTestId("listing-card").first()).toBeVisible();
    await page.waitForTimeout(500);
    expect(await scrollY()).toBe(0);

    await context.close();
  });

  test("panel keeps offers and notices deleted listings", async ({
    browser,
  }) => {
    await setMarketplaceEnabled(true);

    const sellerContext = await newContext(browser, {
      viewport: PANEL_VIEWPORT,
    });
    const buyerContext = await newContext(browser, {
      viewport: PANEL_VIEWPORT,
    });
    await buyerContext.addInitScript(() => {
      const reports: string[] = [];
      (window as unknown as { reports: string[] }).reports = reports;
      navigator.sendBeacon = (_, body) => {
        reports.push(String(body));
        return true;
      };
    });
    const seller = await sellerContext.newPage();
    const buyer = await buyerContext.newPage();

    await registerUser(seller, unique("panelowner"));
    await setPhone(seller, "0664 5556677");
    const kept = await createListingViaAPI(seller, unique("Behalten"));
    const removed = await createListingViaAPI(seller, unique("Entfernt"));
    const slow = await createListingViaAPI(seller, unique("Langsam"));

    await registerUser(buyer, unique("panelbuyer"));
    await openMarketplace(buyer);
    await openInPanel(buyer, kept);
    await panelOf(buyer).getByTestId("phone-required").getByRole("link").click();
    await expect(buyer).toHaveURL(/\/settings\?tab=phone&returnTo=/);
    await buyer.locator('form#phone input[name="phone"]').fill("0664 4445566");
    await buyer
      .locator("form#phone")
      .getByRole("button", { name: "Save" })
      .click();
    await expect(buyer).toHaveURL(`/flohmarkt?listing=${kept}`);

    const amount = panelOf(buyer).locator('input[name="amount"]');
    const message = panelOf(buyer).locator('input[name="message"]');
    await amount.fill("40");
    await message.fill("Freitag?");
    await panelOf(buyer).getByRole("button", { name: "Send offer" }).click();
    await expect(panelOf(buyer).getByTestId("listing-contact")).toBeVisible();

    await openMarketplace(buyer);
    await openInPanel(buyer, kept);
    await expect(amount).toHaveValue("40");
    const heart = cardOf(buyer, kept).getByRole("button", { name: /watch/i });
    await heart.click();
    await expect(heart).toHaveAttribute("aria-pressed", "true");
    await buyer.waitForTimeout(1000);
    await expect(panelOf(buyer).getByTestId("listing-contact")).toBeVisible();
    await expect(amount).toHaveValue("40");
    await expect(message).toHaveValue("Freitag?");

    const views = () =>
      buyer.evaluate(() =>
        (window as unknown as { reports: string[] }).reports
          .flatMap(
            (r) => (JSON.parse(r) as { e: { t: string; p: string }[] }).e,
          )
          .filter((e) => e.t === "page_view")
          .map((e) => e.p),
      );
    await expect.poll(views, { timeout: 10000 }).toEqual([
      "/flohmarkt",
      `/flohmarkt/${kept}`,
    ]);
    await openInPanel(buyer, slow);
    await buyer.keyboard.press("Escape");
    await expect(panelOf(buyer)).toHaveCount(0);
    await expect.poll(views, { timeout: 10000 }).toEqual([
      "/flohmarkt",
      `/flohmarkt/${kept}`,
      `/flohmarkt/${slow}`,
      "/flohmarkt",
    ]);

    const response = await seller.request.delete(
      `${process.env["PUBLIC_API_ADDRESS"]}/api/listings/${removed}`,
    );
    expect(response.ok()).toBe(true);
    await openInPanel(buyer, removed);
    await expect(amount).toHaveCount(0);
    await expect(panelOf(buyer)).toBeVisible();

    await openMarketplace(seller);
    await seller.route(`**/api/listings/${slow}`, async (route) => {
      if (route.request().method() === "DELETE") {
        await new Promise((resolve) => setTimeout(resolve, 2500));
      }
      await route.continue();
    });
    await openInPanel(seller, slow);
    await panelOf(seller).getByRole("button", { name: "Delete" }).click();
    await panelOf(seller)
      .getByRole("button", { name: "Hold to delete" })
      .hover();
    const requested = seller.waitForRequest((r) => r.method() === "DELETE");
    const deleted = seller.waitForResponse(
      (r) => r.request().method() === "DELETE",
    );
    await seller.mouse.down();
    await requested;
    await seller.mouse.up();
    await openInPanel(seller, kept);
    await deleted;
    await expect(cardOf(seller, slow)).toHaveCount(0);
    await expect(panelOf(seller)).toBeVisible();
    await expect(seller).toHaveURL(`/flohmarkt?listing=${kept}`);

    await sellerContext.close();
    await buyerContext.close();
  });

  test("price slider shows prices above the thumbs", async ({ browser }) => {
    await setMarketplaceEnabled(true);

    const context = await newContext(browser, {
      viewport: { width: 390, height: 844 },
      hasTouch: true,
    });
    const page = await context.newPage();

    await registerUser(page, unique("slider"));
    await setPhone(page, "0664 7778899");
    await createFixedPriceListing(page, unique("Turbine billig"), 5);
    await createFixedPriceListing(page, unique("Turbine teuer"), 900);

    await page.goto("/flohmarkt");
    await clearOverlays(page);
    await page.getByRole("button", { name: "Filters" }).click();
    const sheet = page.getByRole("dialog");
    await expect(sheet).toBeVisible();

    const field = sheet.getByTestId("price-range-slider");
    await field.scrollIntoViewIfNeeded();
    await page.waitForTimeout(500);
    if (process.env["SLIDER_SHOTS"]) {
      await sheet.screenshot({
        path: `${process.env["SLIDER_SHOTS"]}/idle.png`,
      });
    }

    const labels = field.getByTestId("price-thumb-label");
    await expect(labels).toHaveCount(2);
    await expect(labels.first()).toBeVisible();
    await expect(labels.first()).toHaveText(/^(€\s?0|0\s?€)$/);
    await expect(labels.last()).toHaveText(/€.*\+$/);

    const thumb = field.getByRole("slider").last();
    const box = (await thumb.boundingBox())!;
    const track = (await field.locator("[data-part=control]").boundingBox())!;
    const x = box.x + box.width / 2;
    const y = box.y + box.height / 2;
    await page.mouse.move(x, y);
    await page.mouse.down();
    const pointerX = track.x + track.width * 0.47;
    await page.mouse.move(pointerX, y, { steps: 8 });
    await expect(thumb).toHaveAttribute("data-dragging", "");
    const draggingBox = (await thumb.boundingBox())!;
    expect(
      Math.abs(draggingBox.x + draggingBox.width / 2 - pointerX),
    ).toBeLessThan(3);
    if (process.env["SLIDER_SHOTS"]) {
      await sheet.screenshot({
        path: `${process.env["SLIDER_SHOTS"]}/dragging.png`,
      });
    }
    const dragged = await labels.last().textContent();
    await page.mouse.up();

    await expect(labels.last()).not.toHaveText(/\+$/);
    expect(dragged).not.toMatch(/\+$/);
    await expect(page).toHaveURL(/price_max=\d+0(&|$)/);

    await context.close();
  });
});
