package feature_test

import (
	"fmt"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheCopyEndpointReturnsALivePromptsBody(t *testing.T) {
	client := tests.New(t)
	prompt := client.Create(factories.Prompt, func(p *models.Prompt) { p.Body = "Summarize this in 3 bullets." })

	client.GetJSON(fmt.Sprintf("/api/prompts/%d/body", prompt.ID)).
		AssertOK().
		AssertJSON(map[string]string{"body": "Summarize this in 3 bullets."})
}

func TestTheCopyEndpointHidesDeletedAndHiddenPrompts(t *testing.T) {
	client := tests.New(t)
	deleted := client.Create(factories.Prompt.State(factories.DeletedPrompt))
	hidden := client.Create(factories.Prompt.State(factories.HiddenPrompt))

	client.GetJSON(fmt.Sprintf("/api/prompts/%d/body", deleted.ID)).AssertNotFound()
	client.GetJSON(fmt.Sprintf("/api/prompts/%d/body", hidden.ID)).AssertNotFound()
	client.GetJSON("/api/prompts/999999999/body").AssertNotFound()
}
