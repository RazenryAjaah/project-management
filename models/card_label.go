package models

type CardLabels struct {
	CardID  int64 `json:"card_internal_id" db:"card_internal_id" gprm:"column:card_internal_id"`
	LabelID int64 `json:"label_internal_id" db:"label_internal_id" gprm:"column:label_internal_id"`
}
