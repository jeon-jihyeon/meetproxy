package control_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/jeon-jihyeon/meetproxy/app/control"
	"github.com/jeon-jihyeon/meetproxy/app/control/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestLookupReceiptOutput(t *testing.T) {
	t.Parallel()
	tcs := []struct {
		name   string
		fields string
		output string
	}{
		{name: "legacy order", fields: `"output":{"text":"\u2028"},"recorded":true`,
			output: `{"text":"\u2028"}`},
		{name: "escaped key", fields: `"out\u0070ut" : { "x" : 1 } ,"recorded":true`,
			output: ` { "x" : 1 } `},
		{name: "case insensitive", fields: `"OUTPUT":true,"recorded":true`, output: `true`},
		{name: "duplicate output", fields: `"output":false,"recorded":true,"output": [ null ] `,
			output: ` [ null ] `},
		{name: "nested output key", fields: `"extra":{"output":false},"output":{"output":true},"recorded":true`,
			output: `{"output":true}`},
		{name: "explicit null", fields: `"recorded":true,"output":null`, output: `null`},
		{name: "large number", fields: `"recorded":true,"output":1e9999`, output: `1e9999`},
		{name: "replacement character", fields: `"recorded":true,"output":"�"`, output: `"�"`},
		{name: "legacy invalid UTF8", fields: "\"recorded\":true,\"output\":\"\xff\"", output: "\"\xff\""},
	}
	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			data := []byte(`{"id":"op1","tool":"click","state":"completed",` + tc.fields + `}`)
			journal := mocks.NewMockJournal(gomock.NewController(t))
			journal.EXPECT().Read(gomock.Any(), "op1").Return(data, true, nil)
			out, exists, err := control.New(nil, journal).Lookup(context.Background(), "op1")
			require.NoError(t, err)
			assert.True(t, exists)
			assert.Equal(t, control.Result{
				ID: "op1", Tool: "click", State: "completed", Recorded: true, Output: json.RawMessage(tc.output),
			}, out)
		})
	}
}

func TestLookupReceiptFraming(t *testing.T) {
	t.Parallel()
	const fields = `"id":"op1","tool":"click","state":"completed","recorded":true,"output":{}`
	tcs := []struct {
		name string
		data string
	}{
		{name: "null key", data: `{` + fields + `,null:0}`},
		{name: "number key", data: `{` + fields + `,1:0}`},
		{name: "boolean key", data: `{` + fields + `,true:0}`},
		{name: "object key", data: `{` + fields + `,{}:0}`},
		{name: "array key", data: `{` + fields + `,[]:0}`},
		{name: "trailing comma", data: `{` + fields + `,}`},
		{name: "missing value", data: `{` + fields + `,"extra":}`},
		{name: "missing colon", data: `{` + fields + `,"extra"0}`},
		{name: "missing separator", data: `{` + fields + ` "extra":0}`},
		{name: "doubled separator", data: `{` + fields + `,,"extra":0}`},
		{name: "concatenated roots", data: `{` + fields + `}{}`},
		{name: "trailing value", data: `{` + fields + `}true`},
		{name: "trailing garbage", data: `{` + fields + `}x`},
		{name: "unclosed object", data: `{` + fields},
		{name: "unclosed array", data: `{` + fields + `,"extra":[}`},
		{name: "Unicode outer whitespace", data: "\u00a0{" + fields + "}"},
		{name: "non object", data: `[]`},
	}
	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			journal := mocks.NewMockJournal(gomock.NewController(t))
			journal.EXPECT().Read(gomock.Any(), "op1").Return([]byte(tc.data), true, nil)
			_, exists, err := control.New(nil, journal).Lookup(context.Background(), "op1")
			assert.True(t, exists)
			assert.ErrorIs(t, err, control.ErrReceipt)
		})
	}
}
