package connector

import "testing"

func TestEveryConnectorHasEnglishDescription(t *testing.T) {
	for _, c := range Registry() {
		if i := c.Info(); i.Description != "" && i.DescriptionEN == "" {
			t.Errorf("%s sem descrição em inglês", i.ID)
		}
	}
}
