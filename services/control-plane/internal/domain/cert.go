package domain
import "time"
func (c *CertificateCredential) NeedsRenewal(now time.Time, threshold time.Duration) bool {
	if c.IsRevoked { return true }
	return now.Add(threshold).After(c.ValidTo)
}
func (c *CertificateCredential) IsValid(now time.Time) bool { return !c.IsRevoked && now.After(c.ValidFrom) && now.Before(c.ValidTo) }
