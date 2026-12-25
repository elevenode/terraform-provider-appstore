package test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetCertificate(t *testing.T) {
	data, _, err := apiClient.CertificatesAPI.CertificatesGetInstance(context.Background(), distributionCertID).Execute()

	require.NoError(t, err)
	assert.Equal(t, distributionCertID, data.Data.Id)
	assert.Equal(t, "certificates", data.Data.Type)
	assert.NotEmpty(t, data.Data.Attributes.SerialNumber)
	assert.NotEmpty(t, data.Data.Attributes.Name)
	assert.NotEmpty(t, data.Data.Attributes.CertificateType)
	assert.NotEmpty(t, data.Data.Attributes.DisplayName)
}

func TestGetBySerialNumber(t *testing.T) {
	certificate, _, err := apiClient.CertificatesAPI.CertificatesGetInstance(context.Background(), distributionCertID).Execute()
	require.NoError(t, err)
	serialNumber := certificate.Data.Attributes.SerialNumber

	data, _, err := apiClient.CertificatesAPI.CertificatesGetCollection(context.Background()).FilterSerialNumber([]string{serialNumber}).Execute()
	require.NoError(t, err)
	assert.Equal(t, 1, len(data.Data))
	assert.Equal(t, serialNumber, data.Data[0].Attributes.SerialNumber)
}
