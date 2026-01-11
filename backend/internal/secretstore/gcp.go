package secretstore

import (
	"context"
	"fmt"
	"strings"

	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	"cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
	"github.com/carloruiz/compliance/internal/logging"
	"github.com/cockroachdb/errors"
)

// GCPSecretStore implements SecretStore using GCP Secret Manager.
type GCPSecretStore struct {
	client    *secretmanager.Client
	projectID string
}

// NewGCPSecretStore creates a new GCP Secret Manager backed store.
func NewGCPSecretStore(ctx context.Context, projectID string) (*GCPSecretStore, error) {
	client, err := secretmanager.NewClient(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create secret manager client")
	}

	logging.Infof(ctx, "initialized GCP secret store for project: %s", projectID)

	return &GCPSecretStore{
		client:    client,
		projectID: projectID,
	}, nil
}

// Get retrieves a secret by name from GCP Secret Manager.
// The name uses path separators (/) which are converted to underscores (_) for GCP.
func (s *GCPSecretStore) Get(ctx context.Context, name string) ([]byte, error) {
	gcpName := strings.ReplaceAll(name, "/", "_")
	fullName := fmt.Sprintf("projects/%s/secrets/%s/versions/latest", s.projectID, gcpName)

	logging.Infof(ctx, "fetching secret: %s", gcpName)

	result, err := s.client.AccessSecretVersion(ctx, &secretmanagerpb.AccessSecretVersionRequest{
		Name: fullName,
	})
	if err != nil {
		return nil, err
	}

	return result.Payload.Data, nil
}

// Set creates or updates a secret in GCP Secret Manager.
// The name uses path separators (/) which are converted to underscores (_) for GCP.
func (s *GCPSecretStore) Set(ctx context.Context, name string, value []byte) error {
	gcpName := strings.ReplaceAll(name, "/", "_")

	logging.Infof(ctx, "setting secret: %s", gcpName)

	// Try to create the secret first
	secretPath := fmt.Sprintf("projects/%s/secrets/%s", s.projectID, gcpName)
	_, err := s.client.CreateSecret(ctx, &secretmanagerpb.CreateSecretRequest{
		Parent:   fmt.Sprintf("projects/%s", s.projectID),
		SecretId: gcpName,
		Secret: &secretmanagerpb.Secret{
			Replication: &secretmanagerpb.Replication{
				Replication: &secretmanagerpb.Replication_Automatic_{
					Automatic: &secretmanagerpb.Replication_Automatic{},
				},
			},
		},
	})
	if err != nil && !isAlreadyExistsError(err) {
		return errors.Wrap(err, "failed to create secret")
	}

	// Add new version with the value
	_, err = s.client.AddSecretVersion(ctx, &secretmanagerpb.AddSecretVersionRequest{
		Parent: secretPath,
		Payload: &secretmanagerpb.SecretPayload{
			Data: value,
		},
	})
	if err != nil {
		return errors.Wrap(err, "failed to add secret version")
	}

	return nil
}

func isAlreadyExistsError(err error) bool {
	return strings.Contains(err.Error(), "AlreadyExists")
}

// Close releases the GCP client resources.
func (s *GCPSecretStore) Close() error {
	return s.client.Close()
}
