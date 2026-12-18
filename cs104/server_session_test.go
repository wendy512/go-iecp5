package cs104

import (
	"testing"
	"time"

	"github.com/juanjorosendo/go-iecp5/asdu"
)

type testServerHandler struct {
	testCommandCalled bool
}

func (h *testServerHandler) InterrogationHandler(asdu.Connect, *asdu.ASDU, asdu.QualifierOfInterrogation) error {
	return nil
}

func (h *testServerHandler) CounterInterrogationHandler(asdu.Connect, *asdu.ASDU, asdu.QualifierCountCall) error {
	return nil
}

func (h *testServerHandler) ReadHandler(asdu.Connect, *asdu.ASDU, asdu.InfoObjAddr) error {
	return nil
}

func (h *testServerHandler) ClockSyncHandler(asdu.Connect, *asdu.ASDU, time.Time) error {
	return nil
}

func (h *testServerHandler) ResetProcessHandler(asdu.Connect, *asdu.ASDU, asdu.QualifierOfResetProcessCmd) error {
	return nil
}

func (h *testServerHandler) DelayAcquisitionHandler(asdu.Connect, *asdu.ASDU, uint16) error {
	return nil
}

func (h *testServerHandler) TestCommandHandler(asdu.Connect, *asdu.ASDU) error {
	h.testCommandCalled = true
	return nil
}

func (h *testServerHandler) ASDUHandler(asdu.Connect, *asdu.ASDU) error {
	return nil
}

func TestServerSessionTestCommandHandler(t *testing.T) {
	// C_TS_NA_1 with Cause=Activation, CommonAddr=0x1234, IOA=0, TestWord=0x55aa
	pack := asdu.NewEmptyASDU(asdu.ParamsWide)
	raw := []byte{byte(asdu.C_TS_NA_1), 0x01, 0x06, 0x00, 0x34, 0x12,
		0x00, 0x00, 0x00, 0xaa, 0x55}
	if err := pack.UnmarshalBinary(raw); err != nil {
		t.Fatalf("UnmarshalBinary() error = %v", err)
	}

	h := &testServerHandler{}
	sf := &SrvSession{handler: h}
	if err := sf.serverHandler(pack); err != nil {
		t.Fatalf("serverHandler() error = %v", err)
	}
	if !h.testCommandCalled {
		t.Fatal("TestCommandHandler was not called")
	}
}
