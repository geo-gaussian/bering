package relational

// SequenceOwner identifies the table column that owns a sequence.
type SequenceOwner struct {
	Schema string
	Table  string
	Column string
}

// Sequence describes a relational sequence.
type Sequence struct {
	Schema    string
	Name      string
	DataType  string
	Start     *int64
	Increment *int64
	MinValue  *int64
	MaxValue  *int64
	Cache     *int64
	Cycle     bool
	OwnedBy   *SequenceOwner
	Comment   string
}

// EffectiveDataType returns the sequence data type, defaulting to bigint.
func (s Sequence) EffectiveDataType() string {
	if s.DataType == "" {
		return "bigint"
	}
	return s.DataType
}

// Validate checks sequence names, options and ownership against the data model.
func (s Sequence) Validate() error {
	if err := validateName("Sequence.schema", s.Schema); err != nil {
		return err
	}
	if err := validateName("Sequence.name", s.Name); err != nil {
		return err
	}
	if err := validateOptionalToken("Sequence.data_type", s.DataType); err != nil {
		return err
	}
	if s.Increment != nil && *s.Increment == 0 {
		return invalid("Sequence.increment must not be zero")
	}
	if s.Cache != nil && *s.Cache <= 0 {
		return invalid("Sequence.cache must be positive")
	}
	if s.MinValue != nil && s.MaxValue != nil && *s.MinValue >= *s.MaxValue {
		return invalid("Sequence.min_value must be less than Sequence.max_value")
	}
	if s.Start != nil && s.MinValue != nil && *s.Start < *s.MinValue {
		return invalid("Sequence.start must not be less than Sequence.min_value")
	}
	if s.Start != nil && s.MaxValue != nil && *s.Start > *s.MaxValue {
		return invalid("Sequence.start must not be greater than Sequence.max_value")
	}
	if s.OwnedBy != nil {
		if err := validateName("Sequence.owned_by.schema", s.OwnedBy.Schema); err != nil {
			return err
		}
		if err := validateName("Sequence.owned_by.table", s.OwnedBy.Table); err != nil {
			return err
		}
		if err := validateName("Sequence.owned_by.column", s.OwnedBy.Column); err != nil {
			return err
		}
	}
	return nil
}
