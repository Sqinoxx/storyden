import { act, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { HoldToConfirmButton } from "./hold-to-confirm";

function setup(onConfirm = vi.fn(), disabled = false) {
  const utils = render(
    <HoldToConfirmButton
      label="Hold to delete"
      holdingLabel="Keep holding"
      doneLabel="Deleting"
      hint="Hold for 3 seconds"
      durationMs={3000}
      disabled={disabled}
      onConfirm={onConfirm}
    />,
  );
  return { ...utils, onConfirm, button: screen.getByRole("button") };
}

function advance(ms: number) {
  act(() => {
    vi.advanceTimersByTime(ms);
  });
}

describe("HoldToConfirmButton", () => {
  beforeEach(() => {
    vi.useFakeTimers({
      toFake: ["requestAnimationFrame", "cancelAnimationFrame", "performance"],
    });
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("confirms after the button is held for the full duration", () => {
    const { onConfirm, button } = setup();

    fireEvent.keyDown(button, { key: " " });
    expect(button).toHaveTextContent("Keep holding");

    advance(2900);
    expect(onConfirm).not.toHaveBeenCalled();

    advance(200);
    expect(onConfirm).toHaveBeenCalledTimes(1);
    expect(button).toHaveTextContent("Deleting");
  });

  it("drains and does not confirm when released early", () => {
    const { onConfirm, button } = setup();

    fireEvent.keyDown(button, { key: "Enter" });
    advance(2000);
    fireEvent.keyUp(button, { key: "Enter" });

    expect(button).toHaveTextContent("Hold to delete");
    advance(4000);
    expect(onConfirm).not.toHaveBeenCalled();
    expect(button.style.getPropertyValue("--hold-progress")).toBe("0.0000");
  });

  it("resets once the caller re-enables it after a failed action", () => {
    const { onConfirm, button, rerender } = setup();

    fireEvent.keyDown(button, { key: " " });
    advance(3100);
    expect(onConfirm).toHaveBeenCalledTimes(1);

    const props = {
      label: "Hold to delete",
      holdingLabel: "Keep holding",
      doneLabel: "Deleting",
      hint: "Hold for 3 seconds",
      onConfirm,
    };
    rerender(<HoldToConfirmButton {...props} disabled />);
    expect(button).toHaveTextContent("Deleting");

    rerender(<HoldToConfirmButton {...props} disabled={false} />);
    expect(button).toHaveTextContent("Hold to delete");
  });

  it("ignores holds while disabled", () => {
    const { onConfirm, button } = setup(vi.fn(), true);

    fireEvent.keyDown(button, { key: " " });
    advance(4000);

    expect(onConfirm).not.toHaveBeenCalled();
  });
});
