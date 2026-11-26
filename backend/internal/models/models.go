package models

type Model struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Parameters    string `json:"parameters"`
	ContextTokens int    `json:"contextTokens"`
}

var Registry = []Model{
	{ID: "petal-1-150m", Name: "Petal 1 150M", Parameters: "150M", ContextTokens: 512},
}

func Get(id string) (Model, bool) {
	for _, model := range Registry {
		if model.ID == id {
			return model, true
		}
	}
	return Model{}, false
}

const CharsPerToken = 4

func (m Model) MaxContextChars() int {
	return m.ContextTokens * CharsPerToken
}
