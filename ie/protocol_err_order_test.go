package ie

import (
	"strings"
	"testing"
)

func TestAbstractSyntaxErrIEWrongOrderOrTooManyOccur(t *testing.T) {
	e := &AbstractSyntaxErr{errCase: &AbstractSyntaxErrIEWrongOrderOrTooManyOccur{}}
	cause, err := e.GetCause()
	if err != nil || cause == nil {
		t.Errorf("GetCause() = %v, %v, want protocol cause", cause, err)
	} else if protocol, ok := cause.Choice.(*CauseProtocol); !ok ||
		protocol.Value != CauseProtocolPresentAbstractSyntaxErrorFalselyConstructedMessage {
		t.Errorf("unexpected cause: %+v", cause.Choice)
	}

	for _, forErrInd := range []bool{false, true} {
		diag, err := e.GetCritDiag(forErrInd)
		if diag != nil || err == nil || !strings.Contains(err.Error(), "Falsely Constructed Message") {
			t.Errorf("GetCritDiag(%t) = %v, %v, want no diagnostics and falsely constructed message error", forErrInd, diag, err)
		}
	}
}
