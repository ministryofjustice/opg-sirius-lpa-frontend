import * as MOJFrontend from "@ministryofjustice/frontend";
import * as GOVUKFrontend from "govuk-frontend";
import "opg-sirius-search-ui";
import autoResizeTextArea from "./auto-resize-text-area.js";
import loadingButton from "./loading-button.js";
import submitLoadingButton from "./submit-loading-button.js";
import select from "./select.js";
import todaysDate from "./todays-date.js";
import showHideFilter from "./show-hide-filter";
import searchController from "./search-controller";
import textEditor from "./text-editor";
import selectTab from "./select-tab";
import handleInsertCheckboxes from "./handle-insert-checkboxes";
import autoClick from "./auto-click";
import handleCreateDocumentButton from "./handle-create-document-button";
import insertSelector from "./insert-selector";
import addressFinder from "./address-finder";
import autoApplyFilter from "./auto-apply-filter";
import showHideCaseSummary from "./show-hide-case-summary";
import disableAfterClick from "./disable-after-click";
import "htmx.org";
import htmx from "htmx.org/dist/htmx.esm";
import documentListSort from "./document-list-sort";
import initPdfViewer from "./pdf-viewer";
import initSiriusHeader from "./sirius-header.js";
import lpaFormSubtype from "./lpa-form-subtype.js";
import showHideTrustCorpActiveRadios from "./show-hide-trust-corp-active-radios.js";
import scrollSectionIntoView from "./scroll-section-into-view.js";
import clearPaymentValue from "./clear-payment-value.js";
import autoCheckSingleAttorneyApplicant from "./auto-check-single-attorney-applicant.js";
import clearBlankSections from "./clear-blank-sections";
import fillCorrespondentDetails from "./fill-correspondent-details.js";
import dateInputToText from "./date-input-to-text";
import actionPanelTabs from "./action-panel-tabs.js";

const prefix = document.body.getAttribute("data-prefix");

GOVUKFrontend.initAll();
MOJFrontend.initAll();
autoResizeTextArea();
select(prefix);
todaysDate();
loadingButton();
submitLoadingButton();
searchController();
showHideFilter();
textEditor();
selectTab();
handleInsertCheckboxes();
autoClick();
handleCreateDocumentButton();
insertSelector();
addressFinder(prefix);
autoApplyFilter();
showHideCaseSummary();
disableAfterClick();
documentListSort();
initPdfViewer();
initSiriusHeader();
lpaFormSubtype();
showHideTrustCorpActiveRadios();
scrollSectionIntoView();
clearPaymentValue();
autoCheckSingleAttorneyApplicant();
clearBlankSections();
fillCorrespondentDetails();
dateInputToText();
actionPanelTabs();

globalThis.htmx = htmx;
// Don't include indicator styles as CSP blocks inline styles
htmx.config.includeIndicatorStyles = false;
// Allow responses with 400 error codes to be swapped in
htmx.config.responseHandling.unshift({ code: "400", swap: true, error: false });

htmx.on("htmx:oobBeforeSwap", (event) => {
  // Don't OOB swap the action panel when a form is already open to avoid the
  // form closing.
  if (event.detail.target.querySelector(".action-panel__form")) {
    event.detail.shouldSwap = false;
  }
});

htmx.on("htmx:afterSettle", (event) => {
  const swapDetails = event.detail;

  // Reinitialise MOJ and GOVUK frontend components after swapping in new content
  // to ensure that they remain interactive
  if (swapDetails.successful) {
    GOVUKFrontend.initAll(swapDetails.target);
    MOJFrontend.initAll(swapDetails.target);
    loadingButton(swapDetails.target);
    select(prefix, swapDetails.target);
    todaysDate(swapDetails.target);
    handleCreateDocumentButton();
    insertSelector(swapDetails.target);
    handleInsertCheckboxes({ scope: swapDetails.target });
    autoClick(swapDetails.target);
    textEditor();
    addressFinder(prefix, swapDetails.target);
    lpaFormSubtype(swapDetails.target);
    scrollSectionIntoView(swapDetails.target);
    showHideTrustCorpActiveRadios(swapDetails.target);
    clearPaymentValue(swapDetails.target);
    autoCheckSingleAttorneyApplicant(swapDetails.target);
    clearBlankSections(swapDetails.target);
    initSiriusHeader();
    showHideFilter(swapDetails.target);
    fillCorrespondentDetails();
    dateInputToText(swapDetails.target);
    documentListSort(swapDetails.target);
    disableAfterClick(swapDetails.target);

    if (swapDetails.pathInfo.responsePath.includes("scrollTo")) {
      const params = new URLSearchParams(swapDetails.pathInfo.responsePath);
      const scrollId = params.get("scrollTo");
      if (scrollId) {
        document
          .querySelector(`#${scrollId}`)
          .scrollIntoView({ behavior: "instant" });
      }
    }

    if (swapDetails.target.id === "document-panel") {
      initPdfViewer(swapDetails.target);
    }
  }
});

if (window.self !== window.parent) {
  const success = document.querySelector('[data-app-reload~="page"]');
  if (success) {
    window.parent.postMessage(
      "form-done",
      `${window.location.protocol}//${window.location.host}`,
    );
  }

  document.querySelectorAll("[data-app-iframe-cancel]").forEach((el) => {
    el.addEventListener("click", (event) => {
      window.parent.postMessage(
        "form-cancel",
        `${window.location.protocol}//${window.location.host}`,
      );
      event.preventDefault();
    });
  });

  const saveAndExit = document.querySelector(
    '[data-app-reload~="saveAndExit"]',
  );
  if (saveAndExit) {
    window.parent.postMessage(
      "form-cancel",
      `${window.location.protocol}//${window.location.host}`,
    );
  }

  const reloadTimeline = document.querySelector(
    '[data-app-reload~="reload-timeline"]',
  );
  if (reloadTimeline) {
    window.parent.postMessage(
      "reload-timeline",
      `${window.location.protocol}//${window.location.host}`,
    );
  }

  const selectCase = document.querySelector("[data-app-select-case]");
  if (selectCase) {
    window.parent.postMessage(
      {
        message: "select-case",
        caseId: selectCase.getAttribute("data-app-select-case"),
      },
      `${window.location.protocol}//${window.location.host}`,
    );
  }

  const actionPanelViewState = document.querySelector(
    "[data-app-action-panel-view-state]",
  );
  if (
    actionPanelViewState &&
    ["wide", "default"].includes(
      actionPanelViewState.getAttribute("data-app-action-panel-view-state"),
    )
  ) {
    window.parent.postMessage(
      {
        message: "update-action-panel-view-state",
        viewState: actionPanelViewState.getAttribute(
          "data-app-action-panel-view-state",
        ),
      },
      `${window.location.protocol}//${window.location.host}`,
    );
  }

  window.addEventListener("message", (event) => {
    if (
      event.origin !== `${window.location.protocol}//${window.location.host}`
    ) {
      return;
    }
    if (event.data === "dark") {
      document.documentElement.classList.add("app-!-html-class--dark");
    } else if (event.data === "light") {
      document.documentElement.classList.remove("app-!-html-class--dark");
    }
  });
}
