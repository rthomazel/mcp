package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInstrumentValidateCrypto(t *testing.T) {
	crypto := Instrument{Symbol: "btcusd", Exchange: " crypto ", Name: "Bitcoin", Currency: "usd", InstrumentType: "crypto"}.Normalize()

	require.NoError(t, crypto.Validate())
	assert.Equal(t, "BTCUSD", crypto.Symbol)
	assert.Equal(t, ExchangeCrypto, crypto.Exchange)

	onExchange := crypto
	onExchange.Exchange = "NASDAQ"
	require.ErrorIs(t, onExchange.Validate(), ErrInvalidInput)

	stock := Instrument{Symbol: "MSFT", Exchange: "NASDAQ", Name: "Microsoft", Currency: "USD", InstrumentType: InstrumentStock}
	require.NoError(t, stock.Validate())
}
