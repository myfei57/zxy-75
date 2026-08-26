package store

import "encoding/json"

func (s *Store) Export() (string, error) {
	raw, err := json.MarshalIndent(s.Snapshot(), "", "  ")
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func (s *Store) Import(raw string) error {
	var snapshot map[string]string
	if err := json.Unmarshal([]byte(raw), &snapshot); err != nil {
		return err
	}
	return s.Restore(snapshot)
}

func EncodeJSON(value any) (string, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func DecodeJSON(raw string, dst any) error {
	return json.Unmarshal([]byte(raw), dst)
}
