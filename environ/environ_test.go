package environ

import (
	"context"
	"sort"
	"testing"

	"github.com/segmentio/chamber/v3/store"
	"github.com/stretchr/testify/assert"
)

func TestEnvironStrict(t *testing.T) {
	cases := []struct {
		name string
		e    Environ
		// default: "chamberme"
		strictVal      string
		pristine       bool
		secrets        map[string]string
		expectedEnvMap map[string]string
		expectedErr    error
	}{
		{
			name: "parent ⊃ secrets (!pristine)",
			e: fromMap(map[string]string{
				"HOME":        "/tmp",
				"DB_USERNAME": "chamberme",
				"DB_PASSWORD": "chamberme",
			}),
			secrets: map[string]string{
				"db_username": "root",
				"db_password": "hunter22",
			},
			expectedEnvMap: map[string]string{
				"HOME":        "/tmp",
				"DB_USERNAME": "root",
				"DB_PASSWORD": "hunter22",
			},
		},

		{
			name: "parent ⊃ secrets with unfilled (!pristine)",
			e: fromMap(map[string]string{
				"HOME":        "/tmp",
				"DB_USERNAME": "chamberme",
				"DB_PASSWORD": "chamberme",
				"EXTRA":       "chamberme",
			}),
			secrets: map[string]string{
				"db_username": "root",
				"db_password": "hunter22",
			},
			expectedErr: ErrStoreMissingKey{Key: "EXTRA", ValueExpected: "chamberme"},
		},

		{
			name: "parent ⊃ secrets (pristine)",
			e: fromMap(map[string]string{
				"HOME":        "/tmp",
				"DB_USERNAME": "chamberme",
				"DB_PASSWORD": "chamberme",
			}),
			pristine: true,
			secrets: map[string]string{
				"db_username": "root",
				"db_password": "hunter22",
			},
			expectedEnvMap: map[string]string{
				"DB_USERNAME": "root",
				"DB_PASSWORD": "hunter22",
			},
		},

		{
			name: "parent with unnormalized key name",
			e: fromMap(map[string]string{
				"HOME":        "/tmp",
				"DB_username": "chamberme",
				"DB_PASSWORD": "chamberme",
			}),
			pristine: true,
			secrets: map[string]string{
				"db_username": "root",
				"db_password": "hunter22",
			},
			expectedErr: ErrExpectedKeyUnnormalized{Key: "DB_username", ValueExpected: "chamberme"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rawSecrets := make([]store.RawSecret, 0, len(tc.secrets))
			for k, v := range tc.secrets {
				rawSecrets = append(rawSecrets, store.RawSecret{
					Key:   k,
					Value: v,
				})
			}
			strictVal := tc.strictVal
			if strictVal == "" {
				strictVal = "chamberme"
			}
			err := tc.e.loadStrictOne(rawSecrets, strictVal, tc.pristine)
			if err != nil {
				assert.EqualValues(t, tc.expectedErr, err)
			} else {
				assert.EqualValues(t, tc.expectedEnvMap, tc.e.Map())
			}
		})
	}
}

// serviceStore returns canned secrets per service; other Store methods are unused
type serviceStore struct {
	store.Store
	secrets map[string][]store.RawSecret
}

func (s serviceStore) ListRaw(ctx context.Context, service string) ([]store.RawSecret, error) {
	return s.secrets[service], nil
}

func TestLoadStrictMultipleServices(t *testing.T) {
	s := serviceStore{secrets: map[string][]store.RawSecret{
		"db":    {{Key: "/db/db_password", Value: "hunter22"}, {Key: "/db/region", Value: "from-db"}},
		"cache": {{Key: "/cache/cache_password", Value: "hunter23"}, {Key: "/cache/region", Value: "from-cache"}},
	}}
	parent := map[string]string{
		"HOME":           "/tmp",
		"DB_PASSWORD":    "chamberme",
		"CACHE_PASSWORD": "chamberme",
		"REGION":         "chamberme",
	}
	filled := map[string]string{
		"DB_PASSWORD":    "hunter22",
		"CACHE_PASSWORD": "hunter23",
		"REGION":         "from-cache", // the last service wins, as without --strict
	}

	t.Run("pristine", func(t *testing.T) {
		e := fromMap(parent)
		assert.NoError(t, e.LoadStrict(context.Background(), s, "chamberme", true, "db", "cache"))
		assert.Equal(t, filled, e.Map())
	})

	t.Run("!pristine", func(t *testing.T) {
		e := fromMap(parent)
		assert.NoError(t, e.LoadStrict(context.Background(), s, "chamberme", false, "db", "cache"))
		assert.Equal(t, "/tmp", e.Map()["HOME"])
		e.Unset("HOME")
		assert.Equal(t, filled, e.Map())
	})

	t.Run("missing from every service", func(t *testing.T) {
		e := fromMap(parent)
		e.Set("EXTRA", "chamberme")
		err := e.LoadStrict(context.Background(), s, "chamberme", false, "db", "cache")
		assert.Equal(t, ErrStoreMissingKey{Key: "EXTRA", ValueExpected: "chamberme"}, err)
	})
}

func TestMap(t *testing.T) {
	cases := []struct {
		name string
		in   Environ
		out  map[string]string
	}{
		{
			"basic",
			Environ([]string{
				"k=v",
			}),
			map[string]string{
				"k": "v",
			},
		},
		{
			"dropping malformed",
			Environ([]string{
				"k=v",
				// should work
				"k2=",
			}),
			map[string]string{
				"k":  "v",
				"k2": "",
			},
		},
		{
			"squash",
			Environ([]string{
				"k=v1",
				"k=v2",
			}),
			map[string]string{
				"k": "v2",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := tc.in.Map()
			assert.EqualValues(t, m, tc.out)
		})
	}
}

func TestFromMap(t *testing.T) {
	cases := []struct {
		name string
		in   map[string]string
		out  Environ
	}{
		{
			"basic",
			map[string]string{
				"k1": "v1",
				"k2": "v2",
			},
			Environ([]string{
				"k1=v1",
				"k2=v2",
			}),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := fromMap(tc.in)
			// maps order is non-deterministic
			sort.Strings(e)
			assert.EqualValues(t, e, tc.out)
		})
	}
}
