const disableAfterClick = (scope) => {
  scope = scope || document;
  scope
    .querySelectorAll(
      'button[type="submit"][data-disable-after-click="true"], input[type="submit"][data-disable-after-click="true"]',
    )
    .forEach((button) => {
      if (!button.form) {
        return false;
      }

      button.form.addEventListener(
        "submit",
        (e) => {
          if (button.hasAttribute("disabled")) {
            e.preventDefault();
            return false;
          }

          button.ariaDisabled = "true";

          setTimeout(() => {
            button.setAttribute("disabled", "true");
          }, 0);
        },
        false,
      );
    });
};

export default disableAfterClick;
