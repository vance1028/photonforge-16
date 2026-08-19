package domain

type TestProgramProgress struct {
	CaseID     string `json:"case_id"`
	ChipLots   int    `json:"chip_lots"`
	Required   int    `json:"required"`
	Completed  int    `json:"completed"`
	Accepted   int    `json:"accepted"`
	InProgress int    `json:"in_progress"`
	Verified   int    `json:"verified"`
	Rejected   int    `json:"rejected"`
	Archived   int    `json:"archived"`
}

func (p TestProgramProgress) Complete() bool {
	return p.Required > 0 && p.Completed >= p.Required && p.Rejected == 0
}

func (p TestProgramProgress) Remaining() int {
	if p.Required <= p.Completed {
		return 0
	}
	return p.Required - p.Completed
}
