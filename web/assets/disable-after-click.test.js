import disableAfterClick from "./disable-after-click";

describe("Disable form submit buttons after click", () => {
  let form;
  let buttons;

  beforeEach(() => {
    jest.useFakeTimers();

    document.body.innerHTML = `
      <form>
        <button type="submit" data-disable-after-click="true">Submit</button>
        <input type="submit" value="Submit2" data-disable-after-click="true" />
      </form>
    `;

    form = document.querySelector("form");
    buttons = document.querySelectorAll(
      "button[type='submit'], input[type='submit']",
    );

    disableAfterClick();

    form.addEventListener("submit", (e) => e.preventDefault());
  });

  afterEach(() => {
    jest.useRealTimers();
    form = null;
    buttons = null;
    document.body.innerHTML = "";
  });

  test("disables submit buttons when submitted via button", () => {
    buttons[0].click();

    expect(buttons[0].ariaDisabled).toBe("true");
    expect(buttons[0].disabled).toBe(false);

    jest.runAllTimers();

    expect(buttons[0].disabled).toBe(true);
    expect(buttons[1].disabled).toBe(true);
  });

  test("disables submit buttons when submitted via input", () => {
    buttons[1].click();

    jest.runAllTimers();

    expect(buttons[0].disabled).toBe(true);
    expect(buttons[1].disabled).toBe(true);
  });

  test("prevents duplicate form submission if button is already disabled", () => {
    const submitSpy = jest.fn();
    form.addEventListener("submit", submitSpy);

    buttons[0].click();
    jest.runAllTimers();
    expect(submitSpy).toHaveBeenCalledTimes(1);

    const submitEvent = new Event("submit", { cancelable: true });
    form.dispatchEvent(submitEvent);

    expect(submitEvent.defaultPrevented).toBe(true);
  });
});
