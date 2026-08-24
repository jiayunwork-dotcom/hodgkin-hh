package integrate

import "fmt"

func flattenConvErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("integration failed")
}
