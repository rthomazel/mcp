package cvm

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
)

func day(value string) time.Time {
	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		panic(err)
	}

	return parsed
}

func archive(t *testing.T, name, content string) []byte {
	t.Helper()

	var buffer bytes.Buffer

	writer := zip.NewWriter(&buffer)
	file, err := writer.Create(name)
	require.NoError(t, err)
	_, err = file.Write([]byte(content))
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	return buffer.Bytes()
}

const november = "TP_FUNDO_CLASSE;CNPJ_FUNDO_CLASSE;ID_SUBCLASSE;DT_COMPTC;VL_TOTAL;VL_QUOTA;VL_PATRIM_LIQ\r\n" +
	"CLASSES - FIF;00.017.024/0001-53;;2026-11-03;1;45.360755300000;1\r\n" +
	"CLASSES - FIF;00.017.024/0001-53;;2026-11-04;1;45.379513800000;1\r\n" +
	"CLASSES - FIF;00.832.435/0001-00;CFKON1794851758;2026-11-04;1;6156.902646000000;1\r\n" +
	"CLASSES - FIF;00.832.435/0001-00;GHCFY1794851302;2026-11-04;1;1.000000000000;1\r\n" +
	"CLASSES - FIF;11.111.111/0001-11;;2026-11-04;1;9.000000000000;1\r\n" +
	"CLASSES - FIF;00.017.024/0001-53;;2026-11-05;1;;1\r\n" +
	"CLASSES - FIF;00.017.024/0001-53;;2026-11-06;0.00;0.000000000000;0.00\r\n"

func server(t *testing.T, files map[string][]byte) (*Client, func() []string) {
	t.Helper()

	var (
		mutex sync.Mutex
		paths []string
	)

	handler := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		paths = append(paths, r.URL.Path)
		mutex.Unlock()

		body, ok := files[r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)

			return
		}

		_, _ = w.Write(body)
	}))
	t.Cleanup(handler.Close)

	return NewClient(handler.URL), func() []string {
		mutex.Lock()
		defer mutex.Unlock()

		return paths
	}
}

func TestFetchQuotas(t *testing.T) {
	client, paths := server(t, map[string][]byte{"/inf_diario_fi_202611.zip": archive(t, "inf_diario_fi_202611.csv", november)})

	funds := []domain.FundKey{{CNPJ: "00017024000153"}, {CNPJ: "00832435000100", Subclass: "CFKON1794851758"}}

	got, err := client.FetchQuotas(context.Background(), funds, day("2026-11-04"), day("2026-11-30"))
	require.NoError(t, err)
	require.Equal(t, []domain.FundQuota{
		{Fund: funds[0], Date: day("2026-11-04"), Quota: "45.379513800000"},
		{Fund: funds[1], Date: day("2026-11-04"), Quota: "6156.902646000000"},
	}, got, "other funds and subclasses, rows before the range, blank quotas and zero quotas are left out")
	require.Equal(t, []string{"/inf_diario_fi_202611.zip"}, paths())
}

func TestFetchQuotasAcrossMonths(t *testing.T) {
	client, paths := server(t, map[string][]byte{"/inf_diario_fi_202611.zip": archive(t, "x.csv", november)})

	got, err := client.FetchQuotas(context.Background(), []domain.FundKey{{CNPJ: "00017024000153"}}, day("2026-10-15"), day("2026-12-01"))
	require.NoError(t, err)
	require.Len(t, got, 2, "October and December have no file and are no data")
	require.Equal(t, []string{"/inf_diario_fi_202610.zip", "/inf_diario_fi_202611.zip", "/inf_diario_fi_202612.zip"}, paths())
}

func TestFetchQuotasOldLayout(t *testing.T) {
	old := "CNPJ_FUNDO;DT_COMPTC;VL_TOTAL;VL_QUOTA\n00.017.024/0001-53;2021-01-04;1;40.5\n"
	client, _ := server(t, map[string][]byte{"/inf_diario_fi_202101.zip": archive(t, "x.csv", old)})

	got, err := client.FetchQuotas(context.Background(), []domain.FundKey{{CNPJ: "00017024000153"}}, day("2021-01-01"), day("2021-01-31"))
	require.NoError(t, err)
	require.Equal(t, []domain.FundQuota{{Fund: domain.FundKey{CNPJ: "00017024000153"}, Date: day("2021-01-04"), Quota: "40.5"}}, got)
}

func TestFetchQuotasErrors(t *testing.T) {
	ctx := context.Background()
	funds := []domain.FundKey{{CNPJ: "00017024000153"}}

	client, _ := server(t, map[string][]byte{"/inf_diario_fi_202611.zip": []byte("not a zip")})
	_, err := client.FetchQuotas(ctx, funds, day("2026-11-01"), day("2026-11-30"))
	require.Error(t, err)

	client, _ = server(t, map[string][]byte{"/inf_diario_fi_202611.zip": archive(t, "x.csv", "A;B\n1;2\n")})
	_, err = client.FetchQuotas(ctx, funds, day("2026-11-01"), day("2026-11-30"))
	require.ErrorContains(t, err, "lacks")
}
