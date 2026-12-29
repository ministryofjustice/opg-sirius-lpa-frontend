describe("Home page", () => {
  beforeEach(() => {
    cy.addMock("/lpa-api/v1/permissions", "GET", {
      status: 200,
      body: {},
    });

    cy.addMock("/config", "GET", {
      status: 200,
      body: {
        featureToggles: {
          poasNewHomePage: true,
        },
      },
    });

    cy.visit("/home");
  });

  it("should display the home page", () => {
    cy.get(".sirius-header").should("exist");
    cy.get(".action-panel__inner").should("exist");
    cy.contains("Home page goes here.");
  });
});
