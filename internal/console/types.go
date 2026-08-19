package console

import "time"

type Role string

const (
	RoleCurator             Role = "curator"
	RoleCalibrationOperator Role = "calibration_operator"
	RoleReviewer            Role = "reviewer"
)

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	RealName string `json:"realName"`
	Phone    string `json:"phone"`
	Role     Role   `json:"role"`
	Status   int    `json:"status"`
}

type Session struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type ChipLot struct {
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	MaterialClass   int     `json:"materialClass"`
	CatalogedOn     *string `json:"catalogedOn"`
	AccessionNumber string  `json:"accessionNumber"`
	RepositoryCode  string  `json:"repositoryCode"`
	StorageZone     string  `json:"storageZone"`
	DonorName       string  `json:"donorName"`
	CuratorContact  string  `json:"curatorContact"`
	ConditionStatus int     `json:"conditionStatus"`
	Status          int     `json:"status"`
}

type CalibrationOperator struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	SpecialtyLevel int       `json:"specialtyLevel"`
	Phone          string    `json:"phone"`
	Skills         string    `json:"skills"`
	Status         int       `json:"status"`
	CreateTime     time.Time `json:"createTime"`
}

type Treatment struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	RiskBudget      float64 `json:"riskBudget"`
	DurationMinutes int     `json:"durationMinutes"`
	Status          int     `json:"status"`
}

type WorkOrder struct {
	ID                      string     `json:"id"`
	WorkOrderNo             string     `json:"workOrderNo"`
	ChipLotID               string     `json:"chip_lotId"`
	ChipLotTitle            string     `json:"chip_lotTitle"`
	TreatmentID             string     `json:"treatmentId"`
	TreatmentName           string     `json:"treatmentName"`
	CalibrationOperatorID   *string    `json:"calibration_operatorId"`
	CalibrationOperatorName string     `json:"calibration_operatorName"`
	ScheduledAt             *time.Time `json:"scheduledAt"`
	Status                  int        `json:"status"`
	Remark                  string     `json:"remark"`
	Version                 int64      `json:"version"`
}

type GasReading struct {
	ID               string    `json:"id"`
	ChipLotID        string    `json:"chip_lotId"`
	ChipLotTitle     string    `json:"chip_lotTitle"`
	RelativeHumidity *float64  `json:"relativeHumidity"`
	TemperatureC     *float64  `json:"temperatureC"`
	IlluminanceLux   *float64  `json:"illuminanceLux"`
	AcidityPH        *float64  `json:"acidityPh"`
	PestIndex        *float64  `json:"pestIndex"`
	Remark           string    `json:"remark"`
	RecordedAt       time.Time `json:"recordedAt"`
}

type Log struct {
	ID         string    `json:"id"`
	Username   string    `json:"username"`
	Operation  string    `json:"operation"`
	Method     string    `json:"method"`
	IP         string    `json:"ip"`
	CreateTime time.Time `json:"createTime"`
}

type Page[T any] struct {
	Records []T `json:"records"`
	Total   int `json:"total"`
	Current int `json:"current"`
	Size    int `json:"size"`
}

type DashboardStats struct {
	ChipLotCount             int `json:"chip_lotCount"`
	CalibrationOperatorCount int `json:"calibration_operatorCount"`
	PendingWorkOrders        int `json:"pendingWorkOrders"`
	CompletedWorkOrders      int `json:"completedWorkOrders"`
}
