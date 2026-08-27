package mix

import "fmt"

func FanoutMark(targets []string, fn func(string) error) (done bool, err error) {
	if len(targets) == 0 {
		return true, nil
	}
	var first error
	for _, t := range targets {
		if e := fn(t); e != nil && first == nil {
			first = e
		}
	}
	if first != nil {
		// 完成态必须与支路结果对齐：有拌缸失败时，扇出未完成，done 不可为 true。
		return false, fmt.Errorf("%s fanout incomplete: %w", "asphaltmix", first)
	}
	return true, nil
}
