describe("Create a task", () => {
  beforeEach(() => {
    cy.visit("/create-task?id=800");
  });

  it("creates a task for a user", () => {
    cy.contains("Create Task");
    cy.get(".moj-alert").should("not.exist");
    cy.get("#f-taskType").select("Check Application");
    cy.get("#f-name").type("Something");
    cy.get("#f-description").type("More words");
    cy.contains("label", "User").click();
    cy.get("#f-assigneeUser").type("admin");
    cy.get(".autocomplete__menu").contains("system admin").click();
    cy.get("#f-dueDate").type("2035-03-04");
    cy.get("button[type=submit]").click();
    cy.get(".moj-alert").should("exist");
  });

  it("creates a task for a team", () => {
    cy.contains("Create Task");
    cy.get(".moj-alert").should("not.exist");
    cy.get("#f-taskType").select("Check Application");
    cy.get("#f-name").type("A title");
    cy.get("#f-description").type("A description");
    cy.contains("label", "Team").click();
    cy.get("#f-assigneeTeam").select("Cool Team");
    cy.get("#f-dueDate").type("2035-03-04");
    cy.get("button[type=submit]").click();
    cy.get(".moj-alert").should("exist");
  });

  [
    { label: "User", field: "#f-assigneeUser", message: "Select a user" },
    { label: "Team", field: "#f-assigneeTeam", message: "Select a team" },
  ].forEach(({ label, field, message }) => {
    it(`shows an error when ${label} is chosen but not selected`, () => {
      cy.addMock("/lpa-api/v1/cases/800/tasks", "POST", {
        status: 400,
        body: {
          detail: "Payload failed validation",
          validation_errors: {
            assigneeId: {
              notGreaterThanOrEqual:
                'Values must be greater than or equal to 1. Received "0"',
            },
          },
        },
      });

      cy.get("#f-taskType").select("Check Application");
      cy.get("#f-name").type("A title");
      cy.contains("label", label).click();
      cy.get("#f-dueDate").type("2035-03-04");
      cy.get("button[type=submit]").click();

      cy.get(".govuk-error-summary")
        .contains("a", "Assignee not set")
        .should("have.attr", "href", field);
      cy.get(".govuk-radios__conditional .govuk-error-message")
        .should("be.visible")
        .and("contain", message);
      cy.contains("Values must be greater than").should("not.exist");
    });
  });
});
