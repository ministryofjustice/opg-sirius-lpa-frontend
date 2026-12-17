package sirius

import "fmt"

type InstructionsPreferences struct {
	Instructions          string `json:"instructions"`
	Preferences           string `json:"preferences"`
	AdditionalInformation string `json:"additionalInfoOldForms"`
}

func (c *Client) UpdateInstructionsPreferences(ctx Context, caseId int, instructions InstructionsPreferences) error {
	return c.put(ctx, fmt.Sprintf("/lpa-api/v1/lpas/%d/instructions-preferences", caseId), instructions, nil)
}
