package config

// LoadActivationTemporaryPassword obtains the shared secret from protected configuration.
func LoadActivationTemporaryPassword() (string, error) {
	s, err := readLocalSettings()
	if err != nil {
		return "", err
	}
	return s.requiredSecret("AUTH_ACTIVATION_TEMPORARY_PASSWORD")
}
