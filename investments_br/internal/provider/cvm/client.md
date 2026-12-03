# Constants

bom = the byte order mark some files start with.

maxFile = 128 MiB, the bound on a month's zip, which is about ten megabytes.

# Types

## Client

1. http \*http.Client, with a 5 minute timeout
2. baseURL string, the CVM's address of the daily files unless a test sets another

Implements domain.QuotaProvider.

# Functions

## NewClient(baseURL string) \*Client

Build a client for the files at baseURL, https://dados.cvm.gov.br/dados/FI/DOC/INF_DIARIO/DADOS when empty.

## Client.Name() string

Return "cvm".

## Client.FetchQuotas(ctx, funds []FundKey, from, to Date) ([]FundQuota, error)

1. For each month from the first date's to the last date's, download `inf_diario_fi_YYYYMM.zip`, once for every fund asked.
2. A month answered with 404 is no data: it is not published yet or comes before the files begin.
3. Read every csv in the zip, semicolon separated. The header names the columns: the CNPJ is CNPJ_FUNDO_CLASSE or, in the older layout, CNPJ_FUNDO; the subclass ID_SUBCLASSE may be missing; the date DT_COMPTC is year-month-day; the quota is VL_QUOTA.
4. Keep the rows whose CNPJ, reduced to its digits, and subclass match a fund asked, and whose date is in the range; a blank quota, one that is not a number or one that is not over zero is no price.
5. Return the quotas ascending by date, the order of the file within a day.

#### Errors

- **1.** wrap a request failure; a status other than 200 and 404 returns an error with the status.
- **3.** a body that is not a zip, a header lacking the CNPJ, date or quota column, or a date that does not parse returns an error naming the file.
