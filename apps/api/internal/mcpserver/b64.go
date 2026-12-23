package mcpserver

import "encoding/base64"

func b64Decode(v string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(v)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}
