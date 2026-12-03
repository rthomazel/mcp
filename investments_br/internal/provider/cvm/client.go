package cvm

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/rthomazel/mcp/investments_br/internal/domain"
	"github.com/rthomazel/mcp/pkg/decimal"
)

const (
	// bom is the byte order mark some files start with.
	bom = "\xef\xbb\xbf"

	defaultBaseURL = "https://dados.cvm.gov.br/dados/FI/DOC/INF_DIARIO/DADOS"
	// maxFile bounds a month's zip, about ten megabytes.
	maxFile = 128 << 20
)

// Client reads fund quotas from the CVM daily files. It implements domain.QuotaProvider.
type Client struct {
	http    *http.Client
	baseURL string
}

var _ domain.QuotaProvider = (*Client)(nil)

// NewClient builds a client for the files at baseURL, the CVM's when empty.
func NewClient(baseURL string) *Client {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	return &Client{http: &http.Client{Timeout: 5 * time.Minute}, baseURL: baseURL}
}

// Name identifies the provider in the updates log.
func (c *Client) Name() string { return "cvm" }

// FetchQuotas returns the quotas of the funds from the first date to the last, inclusive, ascending by
// date, reading the file of each month of the range once. A month with no file is no data.
func (c *Client) FetchQuotas(ctx context.Context, funds []domain.FundKey, from, to decimal.Date) ([]domain.FundQuota, error) {
	wanted := make(map[domain.FundKey]bool, len(funds))
	for _, fund := range funds {
		wanted[fund] = true
	}

	var quotas []domain.FundQuota

	for month := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, time.UTC); !month.After(to); month = month.AddDate(0, 1, 0) {
		found, err := c.fetchMonth(ctx, month, wanted, from, to)
		if err != nil {
			return nil, err
		}

		quotas = append(quotas, found...)
	}

	sort.SliceStable(quotas, func(i, j int) bool { return quotas[i].Date.Before(quotas[j].Date) })

	return quotas, nil
}

func (c *Client) fetchMonth(ctx context.Context, month time.Time, wanted map[domain.FundKey]bool, from, to time.Time) ([]domain.FundQuota, error) {
	name := "inf_diario_fi_" + month.Format("200601")

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/"+name+".zip", nil)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}

	reply, err := c.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("requesting %s: %w", name, err)
	}
	defer func() { _ = reply.Body.Close() }()

	switch {
	case reply.StatusCode == http.StatusNotFound:
		// a month not published yet, or from before the files begin
		return nil, nil
	case reply.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("requesting %s: status %d", name, reply.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(reply.Body, maxFile))
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", name, err)
	}

	archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", name, err)
	}

	var quotas []domain.FundQuota

	for _, file := range archive.File {
		if !strings.HasSuffix(strings.ToLower(file.Name), ".csv") {
			continue
		}

		found, err := readFile(file, wanted, from, to)
		if err != nil {
			return nil, fmt.Errorf("reading %s in %s: %w", file.Name, name, err)
		}

		quotas = append(quotas, found...)
	}

	return quotas, nil
}

// readFile reads the rows of the wanted funds and dates of a semicolon separated file. The CNPJ column
// is CNPJ_FUNDO_CLASSE, and ID_SUBCLASSE may be missing.
func readFile(file *zip.File, wanted map[domain.FundKey]bool, from, to time.Time) ([]domain.FundQuota, error) {
	handle, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("opening: %w", err)
	}
	defer func() { _ = handle.Close() }()

	reader := csv.NewReader(handle)
	reader.Comma = ';'
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("reading the header: %w", err)
	}

	columns := map[string]int{}
	for index, name := range header {
		columns[strings.TrimSpace(strings.TrimPrefix(name, bom))] = index
	}

	cnpj, hasCNPJ := columns["CNPJ_FUNDO_CLASSE"]
	if !hasCNPJ {
		cnpj, hasCNPJ = columns["CNPJ_FUNDO"]
	}

	date, hasDate := columns["DT_COMPTC"]
	quota, hasQuota := columns["VL_QUOTA"]

	if !hasCNPJ || !hasDate || !hasQuota {
		return nil, fmt.Errorf("the header lacks the CNPJ, date or quota column: %v", header)
	}

	subclass, hasSubclass := columns["ID_SUBCLASSE"]

	var quotas []domain.FundQuota

	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return quotas, nil
		}

		if err != nil {
			return nil, fmt.Errorf("reading a row: %w", err)
		}

		if len(record) <= max(cnpj, date, quota) {
			continue
		}

		key := domain.FundKey{CNPJ: digits(record[cnpj])}
		if hasSubclass && subclass < len(record) {
			key.Subclass = strings.TrimSpace(record[subclass])
		}

		if !wanted[key] {
			continue
		}

		day, err := time.Parse(time.DateOnly, strings.TrimSpace(record[date]))
		if err != nil {
			return nil, fmt.Errorf("parsing the date %q: %w", record[date], err)
		}

		if day.Before(from) || day.After(to) {
			continue
		}

		value, err := decimal.Parse(record[quota])
		if err != nil || value.Sign() <= 0 {
			// a quota that is blank, not a number or not over zero is no price: CVM publishes a
			// zero on some days, which would otherwise fail the whole fund
			continue
		}

		quotas = append(quotas, domain.FundQuota{Fund: key, Date: day, Quota: value})
	}
}

func digits(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return r
		}

		return -1
	}, text)
}
