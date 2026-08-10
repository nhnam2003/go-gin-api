package config

import (
	"context"

	"cloud.google.com/go/firestore"
	"firebase.google.com/go"
	"google.golang.org/api/option"
)

func ConnectDB(ctx context.Context, cfg *Config) (*firestore.Client, error) {
	var opts []option.ClientOption
	if cfg.GoogleCredentials != "" {
		opts = append(opts, option.WithCredentialsFile(cfg.GoogleCredentials))
	}

	fbCfg := &firebase.Config{}
	if cfg.FirebaseProjectID != "" {
		fbCfg.ProjectID = cfg.FirebaseProjectID
	}

	app, err := firebase.NewApp(ctx, fbCfg, opts...)
	if err != nil {
		return nil, err
	}

	client, err := app.Firestore(ctx)
	if err != nil {
		return nil, err
	}

	return client, nil
}
