package config

// Validate validates the config. It should be used to validate the config variables' interdependencies.
func (c *Config) Validate() error { _ = "STUB: not implemented"; return nil }

func (c *Config) validateKonnect() error { _ = "STUB: not implemented"; return nil }

func (c *Config) validateKongAdminAPI() error { _ = "STUB: not implemented"; return nil }

func (c *Config) validateFallbackConfiguration() error { _ = "STUB: not implemented"; return nil }

func (c *Config) validateGatewayDiscovery() error {
	_ = "STUB: not implemented"
	// Skip validation if gateway discovery is not enabled.
	return nil
}

func validateClientTLS(clientTLS TLSClientConfig) error { _ = "STUB: not implemented"; return nil }
