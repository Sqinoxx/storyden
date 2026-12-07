package settings

import (
	"testing"

	"github.com/Southclaws/opt"
	"github.com/stretchr/testify/assert"
)

func aiNight(start, end opt.Optional[int]) *Settings {
	return &Settings{Services: opt.New(ServiceSettings{AI: opt.New(AIServiceSettings{
		PDFSummaryNightStart: start,
		PDFSummaryNightEnd:   end,
	})})}
}

func TestAIPDFSummaryNight(t *testing.T) {
	start, end := (&Settings{}).AIPDFSummaryNight()
	assert.Equal(t, 23, start)
	assert.Equal(t, 5, end)

	start, end = aiNight(opt.New(1), opt.New(4)).AIPDFSummaryNight()
	assert.Equal(t, 1, start)
	assert.Equal(t, 4, end)

	start, end = aiNight(opt.New(0), opt.NewEmpty[int]()).AIPDFSummaryNight()
	assert.Equal(t, 0, start)
	assert.Equal(t, 5, end)

	for _, bad := range [][2]int{{3, 3}, {-1, 5}, {23, 24}} {
		start, end = aiNight(opt.New(bad[0]), opt.New(bad[1])).AIPDFSummaryNight()
		assert.Equal(t, 23, start, bad)
		assert.Equal(t, 5, end, bad)
	}
}
