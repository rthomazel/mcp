# Constants

Classes: ClassListed = "LISTED", ClassBankFixed = "BANK_FIXED", ClassCreditSecurity = "CREDIT_SECURITY", ClassFund = "FUND", ClassPensionPlan = "PENSION_PLAN", ClassStructuredNote = "STRUCTURED_NOTE", ClassLiability = "LIABILITY".

Valuation methods: MethodMarked = "MARKED", MethodAccrual = "ACCRUAL", MethodManual = "MANUAL".

Tax bases: TaxBasisDocumented = "DOCUMENTED", TaxBasisAssumed = "ASSUMED", TaxBasisUnknown = "UNKNOWN".

cnpjLength = 14.

The methods each class allows: LISTED marked; BANK_FIXED accrual or manual; CREDIT_SECURITY accrual or manual; FUND marked; PENSION_PLAN marked or manual; STRUCTURED_NOTE manual; LIABILITY accrual or manual.

# Types

## Instrument

1. ID int
2. Class string
3. Name string
4. ValuationMethod string
5. TaxCategory string, the key of the tax rule in the tax configuration, never a list in the schema
6. TaxBasis string
7. Ticker string, LISTED only
8. CNPJ string, digits only, for a FUND and a marked PENSION_PLAN
9. Subclass string, a class of the fund with its own quota, with a CNPJ
10. MaturityClass string, FUND only, the fund's own long or short term status
11. Reference string, MANUAL only, the index the value tracks, for display
12. AgainstInstrumentID int, LIABILITY only, the asset the debt was taken against, 0 for none
13. Terms \*AccrualTerms, required for ACCRUAL, optional for MANUAL, nil for MARKED

An Instrument also serves as a draft that is not yet saved: its ID is ignored and assigned on insert. Implementations name such variables draft. An empty text, a zero AgainstInstrumentID and nil Terms mean the field is not set.

# Functions

## Instrument.Normalize() Instrument

Trim all texts; upper-case class, valuation method, tax category, tax basis, ticker and maturity class; reduce the CNPJ to its digits; normalize the terms when present.

## Instrument.Validate() error

1. if the name or tax category is empty, return ErrInvalidInput.
2. if the class is unknown, or the method is not allowed for it, return ErrInvalidInput.
3. if the tax basis is not one of the TaxBasis constants, return ErrInvalidInput.
4. if the ticker is set for any class other than LISTED, or missing for LISTED, return ErrInvalidInput.
5. if the CNPJ is set for anything other than a FUND or a marked PENSION_PLAN, or missing for those, return ErrInvalidInput.
6. if the CNPJ is not 14 digits, return ErrInvalidInput.
7. if a subclass is set without a CNPJ, or a maturity class for a class other than FUND, return ErrInvalidInput.
8. if a reference is set and the method is not MANUAL, return ErrInvalidInput.
9. if an against instrument is set for a class other than LIABILITY, or is negative, return ErrInvalidInput.
10. if the method is ACCRUAL and terms are missing, or MARKED and terms are set, return ErrInvalidInput.
11. if terms are set, return their validation error.
12. Return nil.

Call Normalize first; Validate does not normalize. Both ignore the ID. Whether the against instrument exists and is not a liability is checked by the store, which can look.
