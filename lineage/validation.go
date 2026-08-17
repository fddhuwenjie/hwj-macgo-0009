package lineage

import (
	"errors"
	"strings"
	"unicode"
	"dataset-lineage/model"
)

var (
	ErrEmptyDatasetID = errors.New("dataset ID 不能为空")
	ErrInvalidTag     = errors.New("发布标签无效")
	ErrNilData        = errors.New("数据不能为 nil")
	ErrEmptyCommand   = errors.New("转换命令不能为空")
)

// validateDatasetID 检查 dataset ID 的合法性。
func validateDatasetID(id string) error {
	if strings.TrimSpace(id) == "" {
		return ErrEmptyDatasetID
	}
	for _, r := range id {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-' {
			return errors.New("dataset ID 包含非法字符")
		}
	}
	return nil
}

// validateTag 检查发布标签的合法性。
func validateTag(tag string) error {
	if strings.TrimSpace(tag) == "" {
		return ErrInvalidTag
	}
	for _, r := range tag {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '.' && r != '-' && r != '_' {
			return ErrInvalidTag
		}
	}
	return nil
}

// validateMetadata 检查元数据键值非空且键不包含空格。
func validateMetadata(metadata map[string]string) error {
	for k, v := range metadata {
		if k == "" {
			return errors.New("元数据键不能为空")
		}
		if strings.ContainsAny(k, " \t\n") {
			return errors.New("元数据键不能包含空白字符")
		}
		if v == "" {
			return errors.New("元数据值不能为空")
		}
	}
	return nil
}

// validateTransformSpec 检查转换规格。
func validateTransformSpec(spec model.TransformSpec) error {
	if strings.TrimSpace(spec.Command) == "" {
		return ErrEmptyCommand
	}
	return nil
}