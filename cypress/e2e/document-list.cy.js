describe("View documents", () => {
  beforeEach(() => {
    // needed for the header bar
    cy.addMock("/lpa-api/v1/persons/1", "GET", {
      status: 200,
      body: {},
    });

    cy.addMock("/lpa-api/v1/persons/1/cases", "GET", {
      status: 200,
      body: {
        cases: [
          {
            caseType: "LPA",
            caseSubtype: "pfa",
            id: 34,
            uId: "7000-1234-1234",
          },
          {
            caseType: "LPA",
            caseSubtype: "hw",
            id: 78,
            uId: "7000-5678-5678",
          },
          {
            caseType: "EPA",
            caseSubtype: "pfa",
            id: 990,
            uId: "7001-0000-5678",
          },
        ],
      },
    });

    cy.addMock(
      "/lpa-api/v1/persons/1/documents?filter=draft:0,preview:0,case:34&limit=999",
      "GET",
      {
        status: 200,
        body: {
          limit: 999,
          metadata: {
            doctype: {
              correspondence: 1,
              order: 0,
              report: 0,
              visit: 0,
              finance: 0,
              other: 0,
            },
            direction: {
              Incoming: 1,
              Outgoing: 0,
              Internal: 0,
            },
          },
          pages: {
            current: 1,
            total: 1,
          },
          total: 1,
          documents: [
            {
              id: 332,
              uuid: "5b4f0ad3-1e4a-4a55-b4a7-3f8e3d2bc3b9",
              type: "LPA",
              friendlyDescription: "LP1F - Finance Instrument",
              createdDate: "29/05/2022 10:07:38",
              direction: "Incoming",
              filename: "LP1F.pdf",
              mimeType: "application/pdf",
              caseItems: [
                {
                  uId: "7000-1234-1234",
                  caseSubtype: "pfa",
                  caseType: "LPA",
                },
              ],
              persons: [],
              subtype: "pfa",
            },
          ],
        },
      },
    );

    cy.addMock(
      "/lpa-api/v1/persons/1/documents?filter=draft:0,preview:0,case:34,case:78&limit=999",
      "GET",
      {
        status: 200,
        body: {
          limit: 999,
          metadata: {
            doctype: {
              correspondence: 3,
              order: 0,
              report: 0,
              visit: 0,
              finance: 0,
              other: 0,
            },
            direction: {
              Incoming: 2,
              Outgoing: 1,
              Internal: 0,
            },
          },
          pages: {
            current: 1,
            total: 1,
          },
          total: 4,
          documents: [
            {
              id: 332,
              uuid: "5b4f0ad3-1e4a-4a55-b4a7-3f8e3d2bc3b9",
              type: "LPA",
              friendlyDescription: "LP1F - Finance Instrument",
              createdDate: "29/05/2022 10:07:38",
              direction: "Incoming",
              filename: "LP1F.pdf",
              mimeType: "application/pdf",
              caseItems: [
                {
                  uId: "7000-1234-1234",
                  caseSubtype: "pfa",
                  caseType: "LPA",
                },
              ],
              persons: [],
              subtype: "pfa",
            },
            {
              id: 443,
              uuid: "c8e3a1df-7b9b-4d45-94d9-2b8fc0d9e0fd",
              type: "LPA",
              friendlyDescription: "LP1H - Health Instrument",
              createdDate: "01/06/2022 15:39:01",
              direction: "Incoming",
              filename: "LP1H.pdf",
              mimeType: "application/pdf",
              caseItems: [
                {
                  uId: "7000-5678-5678",
                  caseSubtype: "hw",
                  caseType: "LPA",
                },
              ],
              subtype: "hw",
            },
            {
              id: 639,
              uuid: "31e6f4c2-5f8b-47c3-bc98-64b47c938e52",
              type: "Save",
              friendlyDescription: "Letter",
              createdDate: "25/07/2022 14:17:13",
              direction: "Outgoing",
              filename: "LP-NA-3A.pdf",
              mimeType: "application/pdf",
              caseItems: [
                {
                  uId: "7000-5678-5678",
                  caseSubtype: "hw",
                  caseType: "LPA",
                },
              ],
              persons: [],
              systemType: "LP-NA-3A",
            },
            {
              id: 640,
              uuid: "42e6f4c2-5f8b-47c3-bc98-64b47c938e52",
              type: "Save",
              friendlyDescription: "Letter",
              createdDate: "26/08/2022 08:11:27",
              direction: "Outgoing",
              notifyStatus: "posted",
              filename: "LP-WHAT.pdf",
              mimeType: "application/pdf",
              caseItems: [
                {
                  uId: "7000-5678-5678",
                  caseSubtype: "hw",
                  caseType: "LPA",
                },
              ],
              persons: [],
              systemType: "LP-WHAT",
            },
          ],
        },
      },
    );

    cy.addMock(
      "/lpa-api/v1/persons/1/documents?filter=draft:0,preview:0&limit=999",
      "GET",
      {
        status: 200,
        body: {
          limit: 999,
          metadata: {
            doctype: {
              correspondence: 5,
              order: 0,
              report: 0,
              visit: 0,
              finance: 0,
              other: 0,
            },
            direction: {
              Incoming: 4,
              Outgoing: 2,
              Internal: 0,
            },
          },
          pages: {
            current: 1,
            total: 1,
          },
          total: 6,
          documents: [
            {
              id: 332,
              uuid: "5b4f0ad3-1e4a-4a55-b4a7-3f8e3d2bc3b9",
              type: "LPA",
              friendlyDescription: "LP1F - Finance Instrument",
              createdDate: "29/05/2022 10:07:38",
              direction: "Incoming",
              filename: "LP1F.pdf",
              mimeType: "application/pdf",
              caseItems: [
                {
                  uId: "7000-1234-1234",
                  caseSubtype: "pfa",
                  caseType: "LPA",
                },
              ],
              persons: [],
              subtype: "pfa",
            },
            {
              id: 443,
              uuid: "c8e3a1df-7b9b-4d45-94d9-2b8fc0d9e0fd",
              type: "LPA",
              friendlyDescription: "LP1H - Health Instrument",
              createdDate: "01/06/2022 15:39:01",
              direction: "Incoming",
              filename: "LP1H.pdf",
              mimeType: "application/pdf",
              caseItems: [
                {
                  uId: "7000-5678-5678",
                  caseSubtype: "hw",
                  caseType: "LPA",
                },
              ],
              subtype: "hw",
            },
            {
              id: 639,
              uuid: "31e6f4c2-5f8b-47c3-bc98-64b47c938e52",
              type: "Save",
              friendlyDescription: "Letter",
              createdDate: "25/07/2022 14:17:13",
              direction: "Outgoing",
              filename: "LP-NA-3A.pdf",
              mimeType: "application/pdf",
              caseItems: [
                {
                  uId: "7000-5678-5678",
                  caseSubtype: "hw",
                  caseType: "LPA",
                },
              ],
              persons: [],
              systemType: "LP-NA-3A",
            },
            {
              id: 640,
              uuid: "42e6f4c2-5f8b-47c3-bc98-64b47c938e52",
              type: "Save",
              friendlyDescription: "Letter",
              createdDate: "26/08/2022 08:11:27",
              direction: "Outgoing",
              notifyStatus: "posted",
              filename: "LP-WHAT.pdf",
              mimeType: "application/pdf",
              caseItems: [
                {
                  uId: "7000-5678-5678",
                  caseSubtype: "hw",
                  caseType: "LPA",
                },
              ],
              persons: [],
              systemType: "LP-WHAT",
            },
            {
              id: 928,
              uuid: "d9e12f73-3ab2-4d24-9a63-6b0b3e49b1c5",
              type: "Application Related",
              friendlyDescription: "EPA.pdf",
              createdDate: "08/01/2025 10:36:41",
              direction: "Incoming",
              filename: "EPA.pdf",
              mimeType: "application/pdf",
              note: {
                description: "Manual Upload",
              },
              caseItems: [
                {
                  uId: "7001-0000-5678",
                  caseSubtype: "pfa",
                  caseType: "EPA",
                },
              ],
              persons: [],
              subtype: "pfa",
            },
            {
              id: 11,
              uuid: "b829b617-8831-4b6b-864b-327a5d84b925",
              type: "Application Related",
              friendlyDescription: "email.msg",
              createdDate: "04/12/2025 14:56:38",
              direction: "Incoming",
              filename: "6931a1268fac6_receiptdateForm.png",
              mimeType: "email",
              note: {
                description: "test",
              },
              caseItems: [],
              persons: [
                {
                  uId: "7000-0000-0000",
                },
              ],
            },
          ],
        },
      },
    );

    cy.addMock("/lpa-api/v1/permissions", "GET", {
      status: 200,
      body: {},
    });

    [
      { id: 34, type: "lpa" },
      { id: 78, type: "lpa" },
      { id: 990, type: "epa" },
    ].forEach((caseItem) => {
      cy.addMock(
        `/lpa-api/v1/${caseItem.type}s/${caseItem.id}/draft-count`,
        "GET",
        {
          status: 200,
          body: {
            draftCount: 1,
          },
        },
      );

      cy.addMock(
        `/lpa-api/v1/cases/${caseItem.id}/tasks?filter=status%3ANot+started%2Cactive%3Atrue&limit=99&sort=duedate%3AASC`,
        "GET",
        {
          status: 200,
          body: {
            tasks: [],
          },
        },
      );
    });

    cy.addMock("/lpa-api/v1/persons/1/references", "GET", {
      status: 200,
      body: [
        {
          referenceId: 123,
        },
      ],
    });
  });

  it("on a person", () => {
    cy.visit("/donor/1/documents");
    cy.contains("Documents (6)");
    cy.contains("Viewing 3 POAs:");

    cy.contains("Name");
    cy.contains("Case number");
    cy.contains("Date created");
    cy.contains("Type");

    cy.intercept("GET", "/donor/1/documents*").as("sortDocuments");
    cy.contains("th", "Name").find("button").click();
    cy.wait("@sortDocuments").then(({ request }) => {
      const params = new URL(request.url).searchParams;
      expect(params.getAll("sort")).to.deep.equal(["name-az"]);
      expect(params.getAll("uid[]")).to.deep.equal([]);
    });
  });

  it("on a single case", () => {
    cy.visit("/donor/1/documents?uid[]=7000-1234-1234");

    cy.contains("Documents (1)");
    cy.contains("Viewing 1 POA:");

    cy.contains("Name");
    cy.contains("Case number").should("not.exist");
    cy.contains("Date created");
    cy.contains("Type");
  });

  it("on multiple cases", () => {
    cy.visit("/donor/1/documents?uid[]=7000-1234-1234&uid[]=7000-5678-5678");

    cy.contains("Documents (4)");
    cy.contains("Viewing 2 POAs:");

    cy.contains("Name");
    cy.contains("Case number");
    cy.contains("th", "Case number")
      .find("button")
      .should("have.value", "case-low-high");
    cy.contains("Date created");
    cy.contains("Type");
  });

  it("sorts from headers with server requests", () => {
    cy.addMock(
      "/lpa-api/v1/persons/1/documents?filter=draft:0,preview:0,case:78&limit=999",
      "GET",
      {
        status: 200,
        body: {
          limit: 999,
          metadata: {
            doctype: {
              correspondence: 2,
              order: 0,
              report: 0,
              visit: 0,
              finance: 0,
              other: 0,
            },
            direction: {
              Incoming: 1,
              Outgoing: 1,
              Internal: 0,
            },
          },
          pages: {
            current: 1,
            total: 1,
          },
          total: 2,
          documents: [
            {
              id: 201,
              uuid: "3bb33aa0-1234-4891-8739-1aa0fbcdee01",
              type: "Save",
              friendlyDescription: "A Document",
              createdDate: "02/09/2024 09:00:00",
              direction: "Outgoing",
              notifyStatus: "posted",
              filename: "a.pdf",
              mimeType: "application/pdf",
              caseItems: [
                {
                  uId: "7000-5678-5678",
                  caseSubtype: "hw",
                  caseType: "LPA",
                },
              ],
              persons: [],
              systemType: "A",
            },
            {
              id: 202,
              uuid: "7cc44bb0-5678-4891-8739-5bb1facdef02",
              type: "Correspondence",
              friendlyDescription: "Z Document",
              createdDate: "03/09/2024 10:00:00",
              direction: "Incoming",
              filename: "z.pdf",
              mimeType: "application/pdf",
              caseItems: [
                {
                  uId: "7000-5678-5678",
                  caseSubtype: "hw",
                  caseType: "LPA",
                },
              ],
              persons: [],
              subtype: "hw",
            },
          ],
        },
      },
    );

    cy.intercept({
      method: "GET",
      pathname: "/donor/1/documents",
      query: { sort: "name-az" },
    }).as("sortNameAscending");
    cy.intercept({
      method: "GET",
      pathname: "/donor/1/documents",
      query: { sort: "name-za" },
    }).as("sortNameDescending");

    cy.visit("/donor/1/documents?uid[]=7000-5678-5678");

    cy.contains("Documents (2)");

    cy.get("table[data-module='moj-sortable-table']").should("not.exist");
    cy.get("th button").should("have.length.at.least", 1);
    cy.get("th[aria-sort='none']").should("have.length.at.least", 1);
    cy.contains("th", "Name")
      .find("svg")
      .should("have.attr", "aria-hidden", "true");

    cy.contains("th", "Date created")
      .find("button")
      .should("have.value", "date-old-new");
    cy.contains("th", "Date created")
      .find("svg")
      .should("have.attr", "aria-hidden", "true");
    cy.contains("th", "Type").find("button").should("have.value", "type-az");

    cy.contains("th", "Name").find("button").click();
    cy.wait("@sortNameAscending").then(({ request }) => {
      expect(request.headers["hx-request"]).to.equal("true");
      expect(new URL(request.url).searchParams.getAll("sort")).to.deep.equal([
        "name-az",
      ]);
      expect(new URL(request.url).searchParams.getAll("uid[]")).to.deep.equal([
        "7000-5678-5678",
      ]);
    });
    cy.contains("th", "Name").should("have.attr", "aria-sort", "ascending");

    cy.contains("th", "Name").find("button").click();
    cy.wait("@sortNameDescending");
    cy.contains("th", "Name").should("have.attr", "aria-sort", "descending");
    cy.get("tbody tr td:nth-child(2) a").then(($links) => {
      const names = [...$links].map((el) => el.textContent.trim());
      expect(names).to.deep.equal(["Z Document", "A Document"]);
    });
  });

  it("sends one sort parameter for each header with multiple cases", () => {
    cy.visit("/donor/1/documents?uid[]=7000-1234-1234&uid[]=7000-5678-5678");
    cy.intercept("GET", "/donor/1/documents*").as("sortDocuments");

    [
      ["Name", "name-az"],
      ["Case number", "case-low-high"],
      ["Date created", "date-new-old"],
      ["Type", "type-az"],
    ].forEach(([header, sort]) => {
      cy.contains("th", header).find("button").click();
      cy.wait("@sortDocuments").then(({ request }) => {
        const params = new URL(request.url).searchParams;
        expect(params.getAll("sort")).to.deep.equal([sort]);
        expect(params.getAll("uid[]")).to.deep.equal([
          "7000-1234-1234",
          "7000-5678-5678",
        ]);
      });
    });
  });

  it("defaults to newest first and toggles the created date sort", () => {
    cy.addMock(
      "/lpa-api/v1/persons/1/documents?filter=draft:0,preview:0,case:78&limit=999",
      "GET",
      {
        status: 200,
        body: {
          limit: 999,
          metadata: {
            doctype: {
              correspondence: 2,
              order: 0,
              report: 0,
              visit: 0,
              finance: 0,
              other: 0,
            },
            direction: {
              Incoming: 1,
              Outgoing: 1,
              Internal: 0,
            },
          },
          pages: {
            current: 1,
            total: 1,
          },
          total: 2,
          documents: [
            {
              id: 201,
              uuid: "3bb33aa0-1234-4891-8739-1aa0fbcdee01",
              type: "Save",
              friendlyDescription: "A Document",
              createdDate: "02/09/2024 09:00:00",
              direction: "Outgoing",
              notifyStatus: "posted",
              filename: "a.pdf",
              mimeType: "application/pdf",
              caseItems: [
                {
                  uId: "7000-5678-5678",
                  caseSubtype: "hw",
                  caseType: "LPA",
                },
              ],
              persons: [],
              systemType: "A",
            },
            {
              id: 202,
              uuid: "7cc44bb0-5678-4891-8739-5bb1facdef02",
              type: "Correspondence",
              friendlyDescription: "Z Document",
              createdDate: "01/09/2025 10:00:00",
              direction: "Incoming",
              filename: "z.pdf",
              mimeType: "application/pdf",
              caseItems: [
                {
                  uId: "7000-5678-5678",
                  caseSubtype: "hw",
                  caseType: "LPA",
                },
              ],
              persons: [],
              subtype: "hw",
            },
          ],
        },
      },
    );

    cy.visit("/donor/1/documents?uid[]=7000-5678-5678");

    cy.contains("Documents (2)");

    cy.get("#document-sort").should("have.value", "date-new-old");
    cy.contains("th", "Date created").should(
      "have.attr",
      "aria-sort",
      "descending",
    );
    cy.contains("th", "Date created")
      .find("svg path")
      .should("have.attr", "d", "M15.4375 7L11 15.8687L6.5625 7L15.4375 7Z");

    cy.get("tbody tr td:nth-child(3)").then(($elems) => {
      const dates = [...$elems].map((elem) => elem.textContent.trim());
      expect(dates).to.deep.equal([
        "01/09/2025 10:00:00",
        "02/09/2024 09:00:00",
      ]);
    });

    cy.contains("th", "Date created").find("button").click();
    cy.contains("th", "Date created").should(
      "have.attr",
      "aria-sort",
      "ascending",
    );
    cy.get("#document-sort").should("have.value", "date-old-new");
    cy.get("tbody tr td:nth-child(3)").then(($elems) => {
      const dates = [...$elems].map((elem) => elem.textContent.trim());
      expect(dates).to.deep.equal([
        "02/09/2024 09:00:00",
        "01/09/2025 10:00:00",
      ]);
    });
  });

  it("does not show selection checkbox for non-PDF documents", () => {
    cy.visit("/donor/1/documents");

    cy.contains("a", "email.msg")
      .closest("tr")
      .find('input[name="document"]')
      .should("not.exist");

    cy.get('input[name="document"]').should("have.length", 5);
  });

  it("an EPA document", () => {
    cy.addMock(
      "/lpa-api/v1/persons/1/documents?filter=draft:0,preview:0,case:990&limit=999",
      "GET",
      {
        status: 200,
        body: {
          limit: 999,
          metadata: {
            doctype: {
              correspondence: 1,
              order: 0,
              report: 0,
              visit: 0,
              finance: 0,
              other: 0,
            },
            direction: {
              Incoming: 1,
              Outgoing: 0,
              Internal: 0,
            },
          },
          pages: {
            current: 1,
            total: 1,
          },
          total: 1,
          documents: [
            {
              id: 928,
              uuid: "d9e12f73-3ab2-4d24-9a63-6b0b3e49b1c5",
              type: "Application Related",
              friendlyDescription: "EPA.pdf",
              createdDate: "08/01/2025 10:36:41",
              direction: "Incoming",
              filename: "EPA.pdf",
              mimeType: "application/pdf",
              note: {
                description: "Manual Upload",
              },
              caseItems: [
                {
                  uId: "7001-0000-5678",
                  caseSubtype: "pfa",
                  caseType: "EPA",
                },
              ],
              persons: [],
              subtype: "pfa",
            },
          ],
        },
      },
    );

    cy.visit("/donor/1/documents?uid[]=7001-0000-5678");

    cy.contains("Documents (1)");
    cy.contains("Viewing 1 POA:");
    cy.contains("EPA");
    cy.contains("Name");
    cy.contains("Case number").should("not.exist");
    cy.contains("Date created");
    cy.contains("Type");
  });

  it("downloads selected document", () => {
    const filename = `selected-single-document-${Date.now()}.pdf`;

    cy.addMock(
      "/lpa-api/v1/documents/download-multiple?id%5B%5D=5b4f0ad3-1e4a-4a55-b4a7-3f8e3d2bc3b9",
      "GET",
      {
        status: 200,
        headers: {
          "Content-Type": "application/pdf",
          "Content-Disposition": `attachment; filename=${filename}`,
        },
        body: "document",
      },
    );

    cy.intercept("POST", "/donor/1/documents*").as("download");

    cy.visit("/donor/1/documents");

    cy.get("#document-5b4f0ad3-1e4a-4a55-b4a7-3f8e3d2bc3b9").check({
      force: true,
    });
    cy.contains("button", "Download").click();

    cy.wait("@download").then(({ request, response }) => {
      const requestContent = [request.url, request.body || ""].join("&");
      expect(decodeURIComponent(requestContent)).to.contain(
        "document=5b4f0ad3-1e4a-4a55-b4a7-3f8e3d2bc3b9",
      );
      expect(response.statusCode).to.eq(200);
      expect(response.headers["content-type"]).to.contain("application/pdf");
    });

    cy.readFile(`${Cypress.config("downloadsFolder")}/${filename}`).should(
      "eq",
      "document",
    );
  });

  it("downloads multiple selected documents", () => {
    const filename = `selected-multiple-documents-${Date.now()}.pdf`;

    cy.addMock(
      "/lpa-api/v1/documents/download-multiple?id%5B%5D=c8e3a1df-7b9b-4d45-94d9-2b8fc0d9e0fd&id%5B%5D=5b4f0ad3-1e4a-4a55-b4a7-3f8e3d2bc3b9",
      "GET",
      {
        status: 200,
        headers: {
          "Content-Type": "application/pdf",
          "Content-Disposition": `attachment; filename=${filename}`,
        },
        body: "document",
      },
    );

    cy.intercept("POST", "/donor/1/documents*").as("download");

    cy.visit("/donor/1/documents");

    cy.get("#document-5b4f0ad3-1e4a-4a55-b4a7-3f8e3d2bc3b9").check({
      force: true,
    });
    cy.get("#document-c8e3a1df-7b9b-4d45-94d9-2b8fc0d9e0fd").check({
      force: true,
    });
    cy.contains("button", "Download").click();

    cy.wait("@download").then(({ request, response }) => {
      const requestContent = [request.url, request.body || ""].join("&");
      expect(decodeURIComponent(requestContent)).to.contain(
        "document=5b4f0ad3-1e4a-4a55-b4a7-3f8e3d2bc3b9",
      );
      expect(decodeURIComponent(requestContent)).to.contain(
        "document=c8e3a1df-7b9b-4d45-94d9-2b8fc0d9e0fd",
      );
      expect(response.statusCode).to.eq(200);
    });

    cy.readFile(`${Cypress.config("downloadsFolder")}/${filename}`).should(
      "eq",
      "document",
    );
  });

  it("shows a validation error when nothing is selected", () => {
    cy.intercept("POST", "/donor/1/documents*").as("submit");

    cy.visit("/donor/1/documents");

    cy.contains("button", "Download").click();

    cy.wait("@submit");

    cy.contains("No document selected");
    cy.contains("Select one or more documents and try again.");
  });

  it("dismisses the validation error", () => {
    cy.intercept("POST", "/donor/1/documents*").as("submit");

    cy.visit("/donor/1/documents");

    cy.contains("button", "Download").click();
    cy.wait("@submit");
    cy.contains("No document selected");

    cy.contains("button", "Dismiss").click();
    cy.wait("@submit");

    cy.contains("No document selected").should("not.exist");
  });

  it("shows success notification when document is deleted", () => {
    cy.visit(
      "/donor/1/documents?success=true&documentFriendlyName=LP1F%20-%20Finance%20Instrument&documentCreatedTime=29/05/2022%2010:07:38",
    );

    cy.get("#govuk-notification-banner-title").contains("File deleted");
    cy.contains("29/05/2022 LP1F - Finance Instrument");
  });

  it("should display the header button labels on hover", () => {
    cy.visit("/donor/1/documents");
    cy.get("#header-button-return-to-timeline").should(
      "have.attr",
      "title",
      "Return to timeline",
    );
    cy.get("#header-button-calendars").should(
      "have.attr",
      "title",
      "Calendars",
    );
  });
});

describe("sort by dropdown", () => {
  const selectSort = (value) => {
    cy.get("#document-sort").select(value);
    cy.location("search").should((search) => {
      expect(new URLSearchParams(search).get("sort")).to.equal(value);
    });
  };

  beforeEach(() => {
    // needed for the header bar
    cy.addMock("/lpa-api/v1/persons/1", "GET", {
      status: 200,
      body: {},
    });

    cy.addMock("/lpa-api/v1/persons/1/cases", "GET", {
      status: 200,
      body: {
        cases: [
          {
            caseType: "LPA",
            caseSubtype: "pfa",
            id: 34,
            uId: "7000-1234-1234",
          },
          { caseType: "LPA", caseSubtype: "hw", id: 78, uId: "7000-5678-5678" },
        ],
      },
    });

    cy.addMock(
      "/lpa-api/v1/persons/1/documents?filter=draft:0,preview:0,case:78&limit=999",
      "GET",
      {
        status: 200,
        body: {
          limit: 999,
          metadata: {
            doctype: {
              correspondence: 2,
              order: 0,
              report: 0,
              visit: 0,
              finance: 0,
              other: 0,
            },
            direction: { Incoming: 1, Outgoing: 1, Internal: 0 },
          },
          pages: { current: 1, total: 1 },
          total: 2,
          documents: [
            {
              id: 201,
              uuid: "3bb33aa0-1234-4891-8739-1aa0fbcdee01",
              type: "Save",
              friendlyDescription: "A Document",
              createdDate: "02/09/2024 09:00:00",
              direction: "Outgoing",
              notifyStatus: "posted",
              filename: "a.pdf",
              mimeType: "application/pdf",
              caseItems: [
                { uId: "7000-5678-5678", caseSubtype: "hw", caseType: "LPA" },
              ],
              persons: [],
              systemType: "A",
            },
            {
              id: 202,
              uuid: "7cc44bb0-5678-4891-8739-5bb1facdef02",
              type: "Correspondence",
              friendlyDescription: "Z Document",
              createdDate: "01/09/2025 10:00:00",
              direction: "Incoming",
              filename: "z.pdf",
              mimeType: "application/pdf",
              caseItems: [
                { uId: "7000-5678-5678", caseSubtype: "hw", caseType: "LPA" },
              ],
              persons: [],
              subtype: "hw",
            },
          ],
        },
      },
    );

    cy.addMock(
      "/lpa-api/v1/persons/1/documents?filter=draft:0,preview:0,case:34,case:78&limit=999",
      "GET",
      {
        status: 200,
        body: {
          limit: 999,
          metadata: {
            doctype: {
              correspondence: 3,
              order: 0,
              report: 0,
              visit: 0,
              finance: 0,
              other: 0,
            },
            direction: { Incoming: 2, Outgoing: 1, Internal: 0 },
          },
          pages: { current: 1, total: 1 },
          total: 4,
          documents: [
            {
              id: 332,
              uuid: "5b4f0ad3-1e4a-4a55-b4a7-3f8e3d2bc3b9",
              type: "LPA",
              friendlyDescription: "LP1F - Finance Instrument",
              createdDate: "29/05/2022 10:07:38",
              direction: "Incoming",
              filename: "LP1F.pdf",
              mimeType: "application/pdf",
              caseItems: [
                { uId: "7000-1234-1234", caseSubtype: "pfa", caseType: "LPA" },
              ],
              persons: [],
              subtype: "pfa",
            },
            {
              id: 443,
              uuid: "c8e3a1df-7b9b-4d45-94d9-2b8fc0d9e0fd",
              type: "LPA",
              friendlyDescription: "LP1H - Health Instrument",
              createdDate: "01/06/2022 15:39:01",
              direction: "Incoming",
              filename: "LP1H.pdf",
              mimeType: "application/pdf",
              caseItems: [
                { uId: "7000-5678-5678", caseSubtype: "hw", caseType: "LPA" },
              ],
              subtype: "hw",
            },
            {
              id: 639,
              uuid: "31e6f4c2-5f8b-47c3-bc98-64b47c938e52",
              type: "Save",
              friendlyDescription: "Letter",
              createdDate: "25/07/2022 14:17:13",
              direction: "Outgoing",
              filename: "LP-NA-3A.pdf",
              mimeType: "application/pdf",
              caseItems: [
                { uId: "7000-5678-5678", caseSubtype: "hw", caseType: "LPA" },
              ],
              persons: [],
              systemType: "LP-NA-3A",
            },
            {
              id: 640,
              uuid: "42e6f4c2-5f8b-47c3-bc98-64b47c938e52",
              type: "Save",
              friendlyDescription: "Letter",
              createdDate: "26/08/2022 08:11:27",
              direction: "Outgoing",
              notifyStatus: "posted",
              filename: "LP-WHAT.pdf",
              mimeType: "application/pdf",
              caseItems: [
                { uId: "7000-5678-5678", caseSubtype: "hw", caseType: "LPA" },
              ],
              persons: [],
              systemType: "LP-WHAT",
            },
          ],
        },
      },
    );

    cy.addMock("/lpa-api/v1/permissions", "GET", {
      status: 200,
      body: {},
    });

    cy.addMock("/lpa-api/v1/lpas/78/draft-count", "GET", {
      status: 200,
      body: {
        draftCount: 1,
      },
    });

    cy.addMock(
      "/lpa-api/v1/cases/78/tasks?filter=status%3ANot+started%2Cactive%3Atrue&limit=99&sort=duedate%3AASC",
      "GET",
      {
        status: 200,
        body: {
          tasks: [],
        },
      },
    );

    cy.addMock("/lpa-api/v1/persons/1/references", "GET", {
      status: 200,
      body: [
        {
          referenceId: 123,
        },
      ],
    });
  });

  it("renders the dropdown with the default sort and all expected options", () => {
    cy.visit("/donor/1/documents?uid[]=7000-5678-5678");
    cy.get("#document-sort").should("exist");
    cy.get("#document-sort").should("have.value", "date-new-old");
    cy.get("#document-sort option[value='']").should(
      "have.text",
      "Select an option",
    );
    const expectedOptions = [
      "date-new-old",
      "date-old-new",
      "direction-incoming",
      "direction-outgoing",
      "type-az",
      "type-za",
      "name-az",
      "name-za",
    ];
    expectedOptions.forEach((value) => {
      cy.get(`#document-sort option[value='${value}']`).should("exist");
    });
  });

  it("uses the default sort for an unsupported or cleared sort", () => {
    cy.visit("/donor/1/documents?uid[]=7000-5678-5678&sort=unsupported");
    cy.get("#document-sort").should("have.value", "date-new-old");
    cy.contains("th", "Date created").should(
      "have.attr",
      "aria-sort",
      "descending",
    );

    selectSort("name-az");
    cy.get("#document-sort").select("");
    cy.get("#document-sort").should("have.value", "date-new-old");
    cy.contains("th", "Date created").should(
      "have.attr",
      "aria-sort",
      "descending",
    );
  });

  it("does not show case number sort options when viewing a single case", () => {
    cy.visit("/donor/1/documents?uid[]=7000-5678-5678");
    cy.get("#document-sort option[value='case-low-high']").should("not.exist");
    cy.get("#document-sort option[value='case-high-low']").should("not.exist");
  });

  it("shows case number sort options when viewing multiple cases", () => {
    cy.visit("/donor/1/documents?uid[]=7000-1234-1234&uid[]=7000-5678-5678");
    cy.get("#document-sort option[value='case-low-high']").should("exist");
    cy.get("#document-sort option[value='case-high-low']").should("exist");
  });

  it("sorts by name A-Z", () => {
    cy.visit("/donor/1/documents?uid[]=7000-5678-5678");
    selectSort("name-az");
    cy.location("search").should((search) => {
      const params = new URLSearchParams(search);
      expect(params.get("sort")).to.equal("name-az");
      expect(params.getAll("uid[]")).to.deep.equal(["7000-5678-5678"]);
    });
    cy.get("tbody tr td:nth-child(2) a").then(($links) => {
      const names = [...$links].map((el) => el.textContent.trim());
      expect(names).to.deep.equal(["A Document", "Z Document"]);
    });
  });

  it("sorts by name Z-A", () => {
    cy.visit("/donor/1/documents?uid[]=7000-5678-5678");
    selectSort("name-za");
    cy.get("tbody tr td:nth-child(2) a").then(($links) => {
      const names = [...$links].map((el) => el.textContent.trim());
      expect(names).to.deep.equal(["Z Document", "A Document"]);
    });
  });

  it("sorts by date created new to old", () => {
    cy.visit("/donor/1/documents?uid[]=7000-5678-5678");
    selectSort("date-old-new");
    selectSort("date-new-old");
    cy.get("tbody tr [data-sort-type='date']").then(($cells) => {
      const dates = [...$cells].map((el) => el.textContent.trim());
      expect(dates).to.deep.equal([
        "01/09/2025 10:00:00",
        "02/09/2024 09:00:00",
      ]);
    });
  });

  it("sorts by date created old to new", () => {
    cy.visit("/donor/1/documents?uid[]=7000-5678-5678");
    selectSort("date-old-new");
    cy.get("tbody tr [data-sort-type='date']").then(($cells) => {
      const dates = [...$cells].map((el) => el.textContent.trim());
      expect(dates).to.deep.equal([
        "02/09/2024 09:00:00",
        "01/09/2025 10:00:00",
      ]);
    });
  });

  it("sorts by direction with incoming first", () => {
    cy.visit("/donor/1/documents?uid[]=7000-5678-5678");
    selectSort("direction-incoming");

    cy.get("tbody tr td:nth-child(2) a").then(($links) => {
      const names = [...$links].map((el) => el.textContent.trim());
      expect(names).to.deep.equal(["Z Document", "A Document"]);
    });
  });

  it("sorts by direction with outgoing first", () => {
    cy.visit("/donor/1/documents?uid[]=7000-5678-5678");
    selectSort("direction-outgoing");

    cy.get("tbody tr td:nth-child(2) a").then(($links) => {
      const names = [...$links].map((el) => el.textContent.trim());
      expect(names).to.deep.equal(["A Document", "Z Document"]);
    });
  });

  it("sorts by document type A-Z", () => {
    cy.visit("/donor/1/documents?uid[]=7000-5678-5678");
    selectSort("type-az");

    cy.get("tbody tr td:nth-child(2) a").then(($links) => {
      const names = [...$links].map((el) => el.textContent.trim());
      expect(names).to.deep.equal(["A Document", "Z Document"]);
    });
  });

  it("sorts by document type Z-A", () => {
    cy.visit("/donor/1/documents?uid[]=7000-5678-5678");
    selectSort("type-za");
    cy.get("tbody tr td:nth-child(2) a").then(($links) => {
      const names = [...$links].map((el) => el.textContent.trim());
      expect(names).to.deep.equal(["Z Document", "A Document"]);
    });
  });

  it("sorts by case number low to high", () => {
    cy.visit("/donor/1/documents?uid[]=7000-1234-1234&uid[]=7000-5678-5678");
    selectSort("case-low-high");

    cy.get("tbody tr [data-sort-type='case']").then(($cells) => {
      const uids = [...$cells].map((el) => el.dataset.sortValue);
      expect(uids[0]).to.equal("7000-1234-1234");
    });
  });

  it("sorts by case number high to low", () => {
    cy.visit("/donor/1/documents?uid[]=7000-1234-1234&uid[]=7000-5678-5678");
    selectSort("case-high-low");
    cy.get("tbody tr [data-sort-type='case']").then(($cells) => {
      const uids = [...$cells].map((el) => el.dataset.sortValue);
      expect(uids[0]).to.equal("7000-5678-5678");
    });
  });

  it("resets any checked document selections when sort is changed", () => {
    cy.visit("/donor/1/documents?uid[]=7000-5678-5678");
    cy.get('input[name="document"]').first().check({ force: true });
    cy.get('input[name="document"]').first().should("be.checked");
    selectSort("name-az");
    cy.get('input[name="document"]').each(($checkbox) => {
      cy.wrap($checkbox).should("not.be.checked");
    });
  });

  it("updates header sort state when using the dropdown", () => {
    cy.visit("/donor/1/documents?uid[]=7000-5678-5678");
    selectSort("name-az");
    cy.get("th button").should("have.length.at.least", 1);
    cy.contains("th", "Name").should("have.attr", "aria-sort", "ascending");
  });
});
