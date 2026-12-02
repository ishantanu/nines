// @vitest-environment jsdom
import { act } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { AccountSetup } from "./account-setup";
import { mockApi, mount, json } from "@/test-support/api";
import { typeInto } from "@/test-support/fields";

let view: ReturnType<typeof mount>;
beforeEach(() => {
  view = mount();
});
afterEach(async () => {
  await view.unmount();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

const field = (id: string) => {
  const node = document.getElementById(id)!;
  return (
    node instanceof HTMLInputElement ? node : node.querySelector("input")
  ) as HTMLInputElement;
};
async function choose(password: string, confirm = password) {
  await typeInto(field("setup-password"), password);
  await typeInto(field("setup-confirm"), confirm);
}
const submitButton = () =>
  [...view.host.querySelectorAll("button")].find(
    (b) => b.textContent?.trim() === "Set password",
  )!;

test("the token is read once from the fragment and dropped from the address bar", async () => {
  const api = mockApi({ "POST /auth/local/setup": {} });
  window.history.replaceState(null, "", "/setup#one-time-setup-token");
  await view.render(<AccountSetup />);
  expect(window.location.hash).toBe("");
  expect(document.title).toBe("Set your password | Nines");
  await choose("short");
  const disabled = (b: HTMLButtonElement) =>
    b.disabled || b.getAttribute("aria-disabled") === "true";
  expect(disabled(submitButton())).toBe(true);
  await choose("a-long-enough-password", "a-different-password");
  expect(view.text()).toContain("do not match");
  await choose("a-long-enough-password");
  await act(async () => submitButton().closest("form")!.requestSubmit());
  expect(api.calls[0].body).toEqual({
    token: "one-time-setup-token",
    password: "a-long-enough-password",
  });
  expect(view.text()).toContain("Password set");
});

test("without a token the page asks for the full link", async () => {
  window.history.replaceState(null, "", "/setup");
  await view.render(<AccountSetup />);
  expect(view.text()).toContain("needs the full setup link");
  expect(document.getElementById("setup-password")).toBeNull();
});

test("a used or expired link says why and clears the fields", async () => {
  mockApi({
    "POST /auth/local/setup": json(
      { error: "This setup link has expired." },
      400,
    ),
  });
  window.history.replaceState(null, "", "/setup#expired-token");
  await view.render(<AccountSetup />);
  await choose("a-long-enough-password");
  await act(async () => submitButton().closest("form")!.requestSubmit());
  expect(view.text()).toContain("This setup link has expired.");
  expect(field("setup-password").value).toBe("");
});
