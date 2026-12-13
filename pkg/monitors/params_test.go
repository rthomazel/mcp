package monitors

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

func decodeParams(t *testing.T, content string) Params {
	t.Helper()

	var params Params

	require.NoError(t, yaml.Unmarshal([]byte(content), &params))

	return params
}

func TestParamsUnknownNamesTheFirstInNameOrder(t *testing.T) {
	err := decodeParams(t, "b: 1\na: 2\nok: 3").Unknown("ok")

	require.Error(t, err)
	assert.Contains(t, err.Error(), `"a"`)
	assert.NoError(t, Params{"ok": 1}.Unknown("ok"))
}

func TestParamsDecimal(t *testing.T) {
	params := decodeParams(t, "text: \"2.5\"\nnumber: 2.5\nbad: abc")

	got, ok, err := params.Decimal("text")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.EqualValues(t, "2.5", got)

	_, ok, err = params.Decimal("missing")
	require.NoError(t, err)
	assert.False(t, ok)

	_, _, err = params.Decimal("number")
	assert.Error(t, err, "an unquoted number is not text")

	_, _, err = params.Decimal("bad")
	assert.Error(t, err)
}

func TestParamsDuration(t *testing.T) {
	params := decodeParams(t, "window: 5 days\nbare: 15\nbad: 15x\nfloat: 1.5")

	got, ok, err := params.Duration("window")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, 5, got.Days)

	_, ok, err = params.Duration("missing")
	require.NoError(t, err)
	assert.False(t, ok)

	for _, key := range []string{"bare", "bad", "float"} {
		_, _, err = params.Duration(key)
		assert.Error(t, err, key)
	}

	_, _, err = params.Duration("bare")
	assert.Contains(t, err.Error(), "unit is missing")
}

func TestParamsMappings(t *testing.T) {
	params := decodeParams(t, "groups:\n  - name: a\n    min_pct: \"5\"\n  - name: b\nscalar: 1\nempty: []\nmixed: [a]")

	got, ok, err := params.Mappings("groups")
	require.NoError(t, err)
	assert.True(t, ok)
	require.Len(t, got, 2)
	assert.Equal(t, "a", got[0]["name"])

	nested, _, err := got[0].Text("name")
	require.NoError(t, err)
	assert.Equal(t, "a", nested)

	for _, key := range []string{"scalar", "empty", "mixed"} {
		_, _, err = params.Mappings(key)
		assert.Error(t, err, key)
	}

	_, ok, err = params.Mappings("missing")
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestParamsInstruments(t *testing.T) {
	params := decodeParams(t, "list: [qqq, \" gld \"]\nheld: HELD\nsingle: qqq\nempty: []\ndup: [a, A]\nnumber: [1]\nblank: [\"\"]")

	got, ok, err := params.Instruments("list")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, []string{"QQQ", "GLD"}, got)

	for _, key := range []string{"held", "single", "empty", "dup", "number", "blank"} {
		_, _, err = params.Instruments(key)
		assert.Error(t, err, key)
	}

	_, ok, err = params.Instruments("missing")
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestParamsBoolean(t *testing.T) {
	params := decodeParams(t, "yes: true\nno: false\ntext: \"true\"\nnumber: 1")

	got, ok, err := params.Boolean("yes")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.True(t, got)

	got, ok, err = params.Boolean("no")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.False(t, got)

	for _, key := range []string{"text", "number"} {
		_, _, err = params.Boolean(key)
		assert.Error(t, err, key)
	}

	_, ok, err = params.Boolean("missing")
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestParamsInstrumentIDs(t *testing.T) {
	params := decodeParams(t, "word: HELD\nlist: [3, 5]\none: 7\ntext: [\"3\"]\nzero: [0]\nfraction: [1.5]\ntwice: [2, 2]\nother: all\nempty: []")

	selection, ok, err := params.InstrumentIDs("word")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, IDSelection{Held: true}, selection)

	selection, _, err = params.InstrumentIDs("list")
	require.NoError(t, err)
	assert.Equal(t, IDSelection{IDs: []int{3, 5}}, selection)

	_, ok, err = params.InstrumentIDs("missing")
	require.NoError(t, err)
	assert.False(t, ok)

	for _, key := range []string{"one", "text", "zero", "fraction", "twice", "other", "empty"} {
		_, _, err := params.InstrumentIDs(key)
		require.Error(t, err, key)
		assert.Contains(t, err.Error(), `"`+key+`"`)
	}
}

func TestParamsInteger(t *testing.T) {
	params := decodeParams(t, "number: 10\ntext: \"10\"\nfraction: 1.5")

	got, ok, err := params.Integer("number")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, 10, got)

	_, ok, err = params.Integer("missing")
	require.NoError(t, err)
	assert.False(t, ok)

	for _, key := range []string{"text", "fraction"} {
		_, _, err := params.Integer(key)
		require.Error(t, err, key)
	}
}

func TestWords(t *testing.T) {
	words, ok, err := Params{"k": []any{" fund ", "Bank_Fixed"}}.Words("k")
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, []string{"FUND", "BANK_FIXED"}, words)

	_, ok, err = Params{}.Words("k")
	require.NoError(t, err)
	require.False(t, ok)

	for name, value := range map[string]any{
		"empty": []any{}, "not a list": "fund", "number": []any{1}, "blank": []any{" "}, "repeated": []any{"a", "A"},
	} {
		_, _, err := Params{"k": value}.Words("k")
		require.Error(t, err, name)
	}
}
