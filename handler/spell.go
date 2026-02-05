package handler

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"gemini-spell-checker/ai"

	"github.com/gofiber/fiber/v2"
	"github.com/google/generative-ai-go/genai"
)

type SpellRequest struct {
	Text string `json:"text"`
}

type Typo struct {
	Word        string   `json:"word"`
	Suggestions []string `json:"suggestions"`
	Start       int      `json:"start"`
	End         int      `json:"end"`
}

type SpellResponse struct {
	CorrectedText string `json:"corrected_text"`
	Typos         []Typo `json:"typos"`
}

func SpellCheck(c *fiber.Ctx) error {

	req := new(SpellRequest)

	if err := c.BodyParser(req); err != nil {
		return fiber.ErrBadRequest
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// ⭐ PRO PROMPT
	prompt := `
You are an advanced spell checker.

Analyze the text and detect ONLY misspelled words.

Return STRICT JSON with this format:

{
 "corrected_text": "...",
 "typos": [
   {
     "word": "example",
     "suggestions": ["example1","example2"],
     "start": 0,
     "end": 7
   }
 ]
}

Rules:
- JSON only
- No markdown
- No explanation
- Keep original language
- Provide max 3 suggestions per typo

Text: "` + req.Text + `"
`

	resp, err := ai.Model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return fiber.ErrInternalServerError
	}

	// 🔥 extract text safely
	var raw string

	if len(resp.Candidates) > 0 {
		for _, part := range resp.Candidates[0].Content.Parts {
			if txt, ok := part.(genai.Text); ok {
				raw += string(txt)
			}
		}
	}

	// 🔥 sanitize (LLM kadang bungkus ```json)
	clean := strings.TrimSpace(raw)
	clean = strings.TrimPrefix(clean, "```json")
	clean = strings.TrimPrefix(clean, "```")
	clean = strings.TrimSuffix(clean, "```")

	var result SpellResponse

	if err := json.Unmarshal([]byte(clean), &result); err != nil {

		// fallback supaya FE tidak crash
		return c.JSON(fiber.Map{
			"corrected_text": req.Text,
			"typos":          []Typo{},
		})
	}

	return c.JSON(result)
}
