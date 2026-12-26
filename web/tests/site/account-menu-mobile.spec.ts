import { Page, expect, test } from "@playwright/test";

import { createAdmin } from "../access_key_admin_assignment";
import { PASSWORD, login, unique } from "../helpers";

test.use({
  viewport: { width: 390, height: 664 },
  hasTouch: true,
  isMobile: true,
});

type Frame = {
  origin: string;
  x: string;
  y: string;
  available: string;
  opacity: number;
};

function sampleOpening(page: Page) {
  return page.evaluate(async () => {
    const trigger = document.querySelector<HTMLElement>(
      "#command-dock__content-container [data-scope='menu'][data-part='trigger']",
    )!;
    const content = document.getElementById(
      trigger.getAttribute("aria-controls")!,
    )!;
    const positioner = content.parentElement!;

    trigger.click();

    const frames: Frame[] = [];
    for (let i = 0; i < 30; i++) {
      await new Promise(requestAnimationFrame);
      if (content.hidden) continue;
      frames.push({
        origin: getComputedStyle(content).transformOrigin,
        x: positioner.style.getPropertyValue("--x"),
        y: positioner.style.getPropertyValue("--y"),
        available: positioner.style.getPropertyValue("--available-height"),
        opacity: Number(getComputedStyle(content).opacity),
      });
    }
    return frames;
  });
}

test("account menu in the mobile bar stays put while the page scrolls and grows from its trigger", async ({
  page,
}) => {
  const handle = unique("menu-admin");

  await createAdmin(page.context(), handle, PASSWORD);
  await login(page, handle);
  await page.goto("/");
  await page.waitForLoadState("networkidle");
  await page.addStyleTag({ content: "body { min-height: 3000px; }" });

  const trigger = page.locator(
    "#command-dock__content-container [data-part='trigger'][data-scope='menu']",
  );
  await expect(trigger).toBeVisible();

  const frames = await sampleOpening(page);
  console.log("frames", JSON.stringify(frames));

  const menu = page.getByRole("menu");
  await expect(menu).toBeVisible();

  const opacityNearEnd = await menu.evaluate((el: HTMLElement) => {
    el.style.animationName = "none";
    void el.offsetWidth;
    el.style.animationName = "";
    const animation = el.getAnimations()[0]!;
    animation.pause();
    animation.currentTime =
      Number(animation.effect!.getComputedTiming().duration) * 0.9;
    const opacity = getComputedStyle(el).opacity;
    animation.finish();
    return opacity;
  });
  expect(opacityNearEnd).toBe("1");

  const positioner = menu.locator("..");
  const measure = () =>
    positioner.evaluate((el) => ({
      position: getComputedStyle(el).position,
      y: (el as HTMLElement).style.getPropertyValue("--y"),
      top: el.getBoundingClientRect().top,
      bottom: el.getBoundingClientRect().bottom,
    }));

  const before = await measure();
  await page.evaluate(() => window.scrollTo(0, 600));
  await page.waitForTimeout(200);
  const after = await measure();
  const triggerBox = (await trigger.boundingBox())!;
  console.log("scroll", JSON.stringify({ before, after, triggerBox }));

  const settled = frames.at(-1)!;
  for (const frame of frames.filter((f) => f.opacity > 0)) {
    expect([frame.origin, frame.x, frame.y]).toEqual([
      settled.origin,
      settled.x,
      settled.y,
    ]);
  }

  expect(after.position).toBe("fixed");
  expect(after.y).toBe(before.y);
  expect(after.top).toBeCloseTo(before.top, 0);
  expect(after.bottom).toBeLessThanOrEqual(triggerBox.y);
});
