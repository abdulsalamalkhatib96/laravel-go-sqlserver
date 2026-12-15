package sqlserver

// MarshalJSON keeps connection and authentication secrets out of structured logs.
func (Config) MarshalJSON() ([]byte, error) { return []byte(`"[redacted]"`), nil }
