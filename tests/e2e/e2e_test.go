//go:build e2e

package e2e_test

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v5"
	"github.com/stretchr/testify/suite"
)

var endpointFlag = flag.String("endpoint", "", "")

type E2ETestSuite struct {
	suite.Suite
	endpoint string
	ctx      context.Context
}

func (s *E2ETestSuite) SetupSuite() {
	if *endpointFlag == "" {
		s.T().Fatal("missing -endpoint")
	}
	s.endpoint = *endpointFlag
	s.ctx = context.Background()
}

func (s *E2ETestSuite) TestResponseSchemas() {
	tcs := []string{
		"note_by_id",
		"transaction_by_id",
		"account_by_id",
		"overview_stats",
		"blocks_list",
		"transactions_list",
		"blocks_table",
	}

	for _, name := range tcs {
		s.Run(name, func() {
			query := string(s.loadFile(name, "query.graphql"))

			var vars map[string]any
			s.loadJSON(name, "query_vars.json", &vars)

			schemaData := s.loadFile(name, "schema_expected.json")
			sch, err := jsonschema.CompileString("schema.json", string(schemaData))
			if err != nil {
				s.T().Fatal(err)
			}

			actual := s.post(s.ctx, query, vars)

			var v any
			if err = json.Unmarshal(actual, &v); err != nil {
				s.T().Fatal(err)
			}

			if err = sch.Validate(v); err != nil {
				s.T().Fatal(err)
			}
		})
	}
}

func (s *E2ETestSuite) post(ctx context.Context, query string, vars map[string]any) []byte {
	s.T().Helper()

	payload := map[string]any{"query": query, "variables": vars}

	b, err := json.Marshal(payload)
	if err != nil {
		s.T().Fatal(err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader(b))
	if err != nil {
		s.T().Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		s.T().Fatal(err)
	}
	defer func() {
		if err = res.Body.Close(); err != nil {
			s.T().Fatal(err)
		}
	}()

	raw, err := io.ReadAll(res.Body)
	if err != nil {
		s.T().Fatal(err)
	}

	return raw
}

func (s *E2ETestSuite) loadFile(dir, file string) []byte {
	s.T().Helper()

	data, err := os.ReadFile(filepath.Join("testdata", dir, file))
	if err != nil {
		s.T().Fatal(err)
	}
	return data
}

func (s *E2ETestSuite) loadJSON(dir, file string, out any) {
	s.T().Helper()

	data := s.loadFile(dir, file)
	if err := json.Unmarshal(data, out); err != nil {
		s.T().Fatal(err)
	}
}

func TestDevnetTestSuite(t *testing.T) {
	suite.Run(t, new(E2ETestSuite))
}
