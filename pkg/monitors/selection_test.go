package monitors

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTickerSelection(t *testing.T) {
	params := decodeParams(t, "held_instruments: true\nlist: [qqq, spy]\nno: false\nbad: \"true\"\nformer: held")

	got, err := params.TickerSelection("list", false)
	require.NoError(t, err)
	assert.Equal(t, Selection[string]{Held: true, Items: []string{"QQQ", "SPY"}}, got)

	only := decodeParams(t, "held_instruments: true")
	got, err = only.TickerSelection("list", false)
	require.NoError(t, err)
	assert.Equal(t, Selection[string]{Held: true}, got)

	listed := decodeParams(t, "list: [qqq]")
	got, err = listed.TickerSelection("list", true)
	require.NoError(t, err)
	assert.Equal(t, Selection[string]{Items: []string{"QQQ"}}, got, "a list alone is not held, even by default")

	for name, content := range map[string]string{
		"neither":          "other: 1",
		"held off no list": "held_instruments: false",
		"held not boolean": "held_instruments: \"true\"\nlist: [a]",
		"former held word": "list: held",
		"empty list":       "list: []",
		"repeated":         "list: [a, A]",
	} {
		_, err := decodeParams(t, content).TickerSelection("list", false)
		assert.Error(t, err, name)
	}
}

func TestSelectionHeldByDefault(t *testing.T) {
	got, err := decodeParams(t, "other: 1").IDSelection("list", true)
	require.NoError(t, err)
	assert.Equal(t, Selection[int]{Held: true}, got)

	_, err = decodeParams(t, "held_instruments: false").IDSelection("list", true)
	assert.Error(t, err, "held off with no list selects nothing")

	got, err = decodeParams(t, "held_instruments: false\nlist: [3]").IDSelection("list", true)
	require.NoError(t, err)
	assert.Equal(t, Selection[int]{Items: []int{3}}, got)
}

func TestSelectionHasAndResolve(t *testing.T) {
	listHeld := func(context.Context) ([]int, error) { return []int{3, 9}, nil }

	listed := Selection[int]{Items: []int{3, 5}}
	assert.True(t, listed.Has(5))
	assert.False(t, listed.Has(9))
	assert.True(t, Selection[int]{Held: true}.Has(9))

	got, err := listed.Resolve(context.Background(), func(context.Context) ([]int, error) {
		t.Fatal("holdings are not read when held_instruments is off")

		return nil, nil
	})
	require.NoError(t, err)
	assert.Equal(t, []int{3, 5}, got)

	got, err = Selection[int]{Held: true, Items: []int{5, 3}}.Resolve(context.Background(), listHeld)
	require.NoError(t, err)
	assert.Equal(t, []int{5, 3, 9}, got, "listed first, held ones added once")

	_, err = Selection[int]{Held: true}.Resolve(context.Background(), func(context.Context) ([]int, error) { return nil, errors.New("down") })
	assert.Error(t, err)
}
