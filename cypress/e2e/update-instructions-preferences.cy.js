describe("update instructions and preferences", () => {
  beforeEach(() => {
    cy.addMock("/lpa-api/v1/cases/2", "GET", {
      status: 200,
      body: {
        id: 2,
        uid: "7000-0000-0000",
        caseSubtype: "pfa",
        applicationType: "Online",
        onlineLpaId: "A12345678901",
        receiptDate: "19/06/2026",
        instructions: "Has instructions",
      },
    });

    cy.addMock("/lpa-api/v1/lpas/2/instructions-preferences", "PUT", {
      status: 200,
      body: {},
    });
  });

  it("edits instructions and preferences content", () => {
    cy.visit("/update-instructions-preferences?id=1&caseId=2");

    cy.contains("Add preferences and instructions");
    cy.contains("Preferences (guidance)");
    cy.contains("Instructions (restrictions and conditions)");
    cy.get("#f-instructions").should("have.value", "Has instructions");

    cy.contains(
      "Additional information (only for part 12 of LPA002 for 2007/2009 forms)",
    );
    cy.get("#f-preferences").type("Some preferences");

    cy.get("button[type=submit]").click();

    cy.url().should("contain", "/update-lpa?id=1&caseId=2");
  });
});
