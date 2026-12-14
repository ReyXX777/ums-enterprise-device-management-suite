package domain
import ("crypto/hmac"; "crypto/sha256"; "encoding/hex"; "encoding/json")
func (p *Policy) ValidateSchema() bool {
	if p.PolicyID == "" || p.Version == "" || p.SchemaVersion <= 0 { return false }
	if p.ConfigPayload == nil { return false }
	return true
}
func SignPayload(policyID, version string, payload map[string]any) string {
	b, _ := json.Marshal(payload)
	return policyID + "|" + version + "|" + string(b)
}
func (p *Policy) VerifySignature(secret string) bool {
	if p.Signature == "" || secret == "" { return false }
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(SignPayload(p.PolicyID, p.Version, p.ConfigPayload)))
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(p.Signature))
}
func Sign(policyID, version string, payload map[string]any, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret)); mac.Write([]byte(SignPayload(policyID, version, payload))); return hex.EncodeToString(mac.Sum(nil))
}
