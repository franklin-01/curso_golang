package armazem

import "encoding/json"

func paraJSON(m map[string]string) ([]byte, error) {
	return json.MarshalIndent(m, "", "  ")
}

func deJSON(dados []byte) (map[string]string, error) {
	var m map[string]string
	err := json.Unmarshal(dados, &m)
	return m, err
}
