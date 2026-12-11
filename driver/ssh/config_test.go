package ssh

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSSHConfigEncodeWithDSN(t *testing.T) {
	dsn := "postgres://user:password@host:5439/db?query1=val1&query2=val2"

	config := Config{
		User:       "ssh_user",
		Port:       22,
		Host:       "ssh_host",
		PrivateKey: []byte("myprivate_key&val"),
	}

	result, err := config.EncodeWithDSN(dsn)
	require.Nil(t, err)
	require.Equal(t, "postgres://ssh_user@ssh_host:22/user:password@host:5439/db?query1=val1&query2=val2&ssh_private_key=myprivate_key%26val", result)
}

func TestSSHConfigDecodeWithDSN(t *testing.T) {
	t.Run("valid dsn", func(t *testing.T) {
		encodedDSN := "postgres://ssh_user@ssh_host:22/user:password@host:5439/db?query1=val1&query2=val2&ssh_private_key=myprivate_key%26val"
		config := &Config{}

		whDSN, err := config.DecodeFromDSN(encodedDSN)
		require.Nil(t, err)
		require.Equal(t, "postgres://user:password@host:5439/db?query1=val1&query2=val2", whDSN)

		require.Equal(t, config.Host, "ssh_host")
		require.Equal(t, config.Port, 22)
		require.Equal(t, config.User, "ssh_user")
		require.Equal(t, string(config.PrivateKey), "myprivate_key&val")
	})
	t.Run("invalid dsn", func(t *testing.T) {
		testCases := []struct {
			name       string
			encodedDSN string
		}{
			{
				name:       "splitting by :// gives unexpected results",
				encodedDSN: "postgres://ssh_user@http://ssh_host/:22/user:password@host:5439/db?query1=val1&query2=val2&ssh_private_key=myprivate_key%26val",
			},
			{
				name:       "missing / after ssh_port",
				encodedDSN: "postgres://ssh_user@ssh_host:22",
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := (&Config{}).DecodeFromDSN(tc.encodedDSN)
				require.Error(t, err)
			})
		}
	})
}

func TestSSHConfigEncodeWithDSNEscapesUser(t *testing.T) {
	dsn := "postgres://user:password@host:5439/db?sslmode=disable"
	config := Config{
		User:       "bad user@x/y",
		Port:       22,
		Host:       "ssh_host",
		PrivateKey: []byte("-----BEGIN OPENSSH PRIVATE KEY-----secret"),
	}

	encoded, err := config.EncodeWithDSN(dsn)
	require.NoError(t, err)

	decoded := &Config{}
	whDSN, err := decoded.DecodeFromDSN(encoded)
	require.NoError(t, err)
	require.Equal(t, dsn, whDSN)
	require.Equal(t, config.User, decoded.User)
	require.Equal(t, "ssh_host", decoded.Host)
	require.Equal(t, config.PrivateKey, decoded.PrivateKey)
}

func TestSSHConfigEncodeWithDSNRejectsInvalidHost(t *testing.T) {
	for _, host := range []string{"", "h/x", "u@h", "h?x", "h#x", "h:1", "h x"} {
		_, err := (&Config{User: "u", Host: host, Port: 22, PrivateKey: []byte("k")}).EncodeWithDSN("postgres://u:p@db:5432/x")
		require.ErrorIs(t, err, ErrInvalidSSHHost, host)
	}
}

func TestSSHConfigErrorsDoNotLeakDSN(t *testing.T) {
	const secret = "PRIVATEKEYMATERIAL"
	encodedDSN := "postgres://a b@h:22/u:dbpassword@db:5432/x?ssh_private_key=" + secret

	_, err := (&Config{}).DecodeFromDSN(encodedDSN)
	require.Error(t, err)
	require.NotContains(t, err.Error(), secret)
	require.NotContains(t, err.Error(), "dbpassword")

	_, err = (&Driver{}).OpenConnector(encodedDSN)
	require.Error(t, err)
	require.NotContains(t, err.Error(), secret)
	require.NotContains(t, err.Error(), "dbpassword")

	_, err = (&Config{User: "u", Host: "h", Port: 22, PrivateKey: []byte(secret)}).EncodeWithDSN("postgres://u:dbpassword@db:5432/x\x7f")
	require.Error(t, err)
	require.NotContains(t, err.Error(), "dbpassword")
}
