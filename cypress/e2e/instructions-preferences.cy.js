describe("viewing instructions and preferences", () => {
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
        preferences: "Has preferences",
        additionalInfoOldForms: "Has old forms info",
      },
    });
  });

  it("displays instructions and preferences content", () => {
    cy.visit("/instructions-preferences?id=1&caseId=2");

    cy.contains("View preferences and instructions");

    cy.contains("Preferences (guidance)");
    cy.contains("Has preferences");

    cy.contains("Instructions (restrictions and conditions)");
    cy.contains("Has instructions");

    cy.contains(
      "Additional information (only for part 12 of LPA002 for 2007/2009 forms)",
    );
    cy.contains("Has old forms info");
  });
});
