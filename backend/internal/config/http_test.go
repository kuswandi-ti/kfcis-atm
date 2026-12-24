package config

import "testing"

func TestLoadHTTPAddressDefaultsToLoopbackPort8080(t *testing.T) {
	unsetEnvironment(t, "HTTP_HOST")
	unsetEnvironment(t, "HTTP_PORT")

	address, err := LoadHTTPAddress()
	if err != nil || address != "127.0.0.1:8080" {
		t.Fatalf("LoadHTTPAddress() = (%q, %v), want 127.0.0.1:8080 and no error", address, err)
	}
}

func TestLoadHTTPAddressWithExplicitHost(t *testing.T) {
	unsetEnvironment(t, "HTTP_PORT")
	tests := []struct {
		host string
		want string
	}{
		{host: "127.0.0.2", want: "127.0.0.2:8080"},
		{host: "::1", want: "[::1]:8080"},
	}
	for _, test := range tests {
		t.Run(test.host, func(t *testing.T) {
			t.Setenv("HTTP_HOST", test.host)

			address, err := LoadHTTPAddress()
			if err != nil || address != test.want {
				t.Fatalf("LoadHTTPAddress() = (%q, %v), want %q and no error", address, err, test.want)
			}
		})
	}
}

func TestLoadHTTPAddressRejectsInvalidHost(t *testing.T) {
	unsetEnvironment(t, "HTTP_PORT")
	for _, value := range []string{"", " ", "invalid-host", "0.0.0.0", "::", "192.0.2.1", "127.0.0.1:8080", "::1%zone"} {
		t.Run("host="+value, func(t *testing.T) {
			t.Setenv("HTTP_HOST", value)

			address, err := LoadHTTPAddress()
			const want = "HTTP_HOST must be a loopback IP address without a zone"
			if address != "" || err == nil || err.Error() != want {
				t.Fatalf("LoadHTTPAddress() = (%q, %v), want empty address and error %q", address, err, want)
			}
		})
	}
}

func TestLoadHTTPAddressWithExplicitPort(t *testing.T) {
	unsetEnvironment(t, "HTTP_HOST")
	for _, port := range []string{"1", "8090", "65535"} {
		t.Run(port, func(t *testing.T) {
			t.Setenv("HTTP_PORT", port)

			address, err := LoadHTTPAddress()
			want := "127.0.0.1:" + port
			if err != nil || address != want {
				t.Fatalf("LoadHTTPAddress() = (%q, %v), want %q and no error", address, err, want)
			}
		})
	}
}

func TestLoadHTTPAddressRejectsInvalidPort(t *testing.T) {
	unsetEnvironment(t, "HTTP_HOST")
	for _, value := range []string{"", " ", "invalid-port", "-1", "0", "65536"} {
		t.Run("port="+value, func(t *testing.T) {
			t.Setenv("HTTP_PORT", value)

			address, err := LoadHTTPAddress()
			const want = "HTTP_PORT must be an integer between 1 and 65535"
			if address != "" || err == nil || err.Error() != want {
				t.Fatalf("LoadHTTPAddress() = (%q, %v), want empty address and error %q", address, err, want)
			}
		})
	}
}
