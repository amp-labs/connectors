package search

import "github.com/amp-labs/connectors/common"

type RawFilter struct {
	Condition string
}

func (r RawFilter) RawFilterType() string {
	return RawTypeFilterConditions
}

func (r RawFilter) FromFilter(filter any) (RawFilter, error) {
	condition, err := common.StringFilterValue(filter)
	if err != nil {
		return RawFilter{}, err
	}

	return RawFilter{Condition: condition}, nil
}

func getOptionalRawCondition(params *common.SearchParams) (string, error) {
	if params.RawFilter == nil {
		return "", nil
	}

	filter, err := common.RawFilterAs[RawFilter](*params.RawFilter)
	if err != nil {
		return "", err
	}

	return filter.Condition, nil
}
