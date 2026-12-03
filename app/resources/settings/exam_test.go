package settings

import (
	"testing"

	"github.com/Southclaws/opt"
	"github.com/stretchr/testify/assert"
)

func TestExamSettingsDefaults(t *testing.T) {
	s := &Settings{}

	assert.Equal(t, DefaultExams, s.Exams())
	assert.True(t, s.ExamFieldRequired("study_tips"))
	assert.False(t, s.ExamLogoAsset().Ok())

	exams := s.Exams()
	exams[0].Name = "changed"
	exams[0].Subjects[0].Name = "changed"
	assert.Equal(t, "Physikum", DefaultExams[0].Name)
	assert.Equal(t, "Anatomie", DefaultExams[0].Subjects[0].Name)
}

func TestExamSettingsConfigured(t *testing.T) {
	s := &Settings{Services: opt.New(ServiceSettings{Exam: opt.New(ExamServiceSettings{
		Exams:          opt.New([]ExamType{{ID: "z1", Name: "Z1", Subjects: []ExamSubject{{ID: "physik", Name: "Physik"}}}}),
		RequiredFields: opt.New(map[string]bool{"study_tips": false, "questions": true}),
		LogoAsset:      opt.New("logo"),
	})})}

	assert.Equal(t, []ExamType{{ID: "z1", Name: "Z1", Subjects: []ExamSubject{{ID: "physik", Name: "Physik"}}}}, s.Exams())
	assert.False(t, s.ExamFieldRequired("study_tips"))
	assert.True(t, s.ExamFieldRequired("questions"))
	assert.True(t, s.ExamFieldRequired("grade"))
	assert.Equal(t, "logo", s.ExamLogoAsset().OrZero())
}

func TestExamSettingsMerge(t *testing.T) {
	dst := Settings{Services: opt.New(ServiceSettings{Exam: opt.New(ExamServiceSettings{
		RequiredFields: opt.New(map[string]bool{"study_tips": false}),
		LogoAsset:      opt.New("logo"),
	})})}

	err := dst.Merge(Settings{Services: opt.New(ServiceSettings{Exam: opt.New(ExamServiceSettings{
		RequiredFields: opt.New(map[string]bool{"questions": false}),
	})})})
	assert.NoError(t, err)

	assert.False(t, dst.ExamFieldRequired("study_tips"))
	assert.False(t, dst.ExamFieldRequired("questions"))
	assert.Equal(t, "logo", dst.ExamLogoAsset().OrZero())
}
