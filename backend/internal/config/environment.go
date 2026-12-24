package config

import "errors"

// LoadEnvironment reads the deployment environment without inferring a default.
func LoadEnvironment() (string, error) {
	environment, err := requiredString("APP_ENV")
	if err != nil {
		return "", err
	}

	switch environment {
	case "development", "production":
		return environment, nil
	default:
		return "", errors.New("APP_ENV must be development or production")
	}
}
