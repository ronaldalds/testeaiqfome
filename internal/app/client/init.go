package client

func New(config Config) (*Router, error) {
	service := Service{
		Config: config,
	}

	controller := Controller{
		AppName:    config.AppName,
		AppVersion: config.AppVersion,
		Service:    &service,
	}

	router := Router{
		Controller: &controller,
		jwtSecret:  config.Secret,
	}

	return &router, nil
}
