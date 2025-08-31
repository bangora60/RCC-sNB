package ngap_api

import (
	"context"
	"fmt"
	"log"

	"github.com/omec-project/ngap/ngapType"
)

// ExampleAMFHandler implements AMFHandler interface
type ExampleAMFHandler struct {
	// Add AMF specific fields here
}

// ExampleGNBHandler implements GNBHandler interface
type ExampleGNBHandler struct {
	// Add gNB specific fields here
}

// AMF Handler implementations
// NG Setup 절차 (비활성화 - 내부 함수 호출에서는 불필요)
/*
func (h *ExampleAMFHandler) ProcessNGSetup(request *NGSetupRequest) (*NGSetupResponse, error) {
	log.Printf("AMF: Processing NG Setup Request")

	// Create response
	response := &NGSetupResponse{
		AMFName: &ngapType.AMFName{
			Value: "AMF",
		},
		ServedGUAMIList: &ngapType.ServedGUAMIList{
			List: []ngapType.ServedGUAMIItem{},
		},
		RelativeAMFCapacity: &ngapType.RelativeAMFCapacity{
			Value: 255,
		},
		PLMNSupportList: &ngapType.PLMNSupportList{
			List: []ngapType.PLMNSupportItem{},
		},
		CriticalityDiagnostics: nil,
	}

	return response, nil
}
*/

func (h *ExampleAMFHandler) ProcessInitialUEMessage(request *InitialUEMessageRequest) (*InitialUEMessageResponse, error) {
	log.Printf("AMF: Processing Initial UE Message")

	response := &InitialUEMessageResponse{
		AMFUENGAPID: &ngapType.AMFUENGAPID{
			Value: 1,
		},
		RANPagingPriority:      nil,
		NASPDU:                 nil,
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleAMFHandler) ProcessDownlinkNASTransport(request *DownlinkNASTransportRequest) (*DownlinkNASTransportResponse, error) {
	log.Printf("AMF: Processing Downlink NAS Transport")

	response := &DownlinkNASTransportResponse{
		RANPagingPriority:      nil,
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleAMFHandler) ProcessUplinkNASTransport(request *UplinkNASTransportRequest) (*UplinkNASTransportResponse, error) {
	log.Printf("AMF: Processing Uplink NAS Transport")

	response := &UplinkNASTransportResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleAMFHandler) ProcessInitialContextSetup(request *InitialContextSetupRequest) (*InitialContextSetupResponse, error) {
	log.Printf("AMF: Processing Initial Context Setup")

	response := &InitialContextSetupResponse{
		AMFUENGAPID: &ngapType.AMFUENGAPID{
			Value: 1,
		},
		RANUENGAPID: &ngapType.RANUENGAPID{
			Value: 1,
		},
		PDUSessionResourceSetupListCxtRes:         nil,
		PDUSessionResourceFailedToSetupListCxtRes: nil,
		CriticalityDiagnostics:                    nil,
	}

	return response, nil
}

func (h *ExampleAMFHandler) ProcessUEContextReleaseRequest(request *UEContextReleaseRequest) (*UEContextReleaseResponse, error) {
	log.Printf("AMF: Processing UE Context Release Request")

	response := &UEContextReleaseResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleAMFHandler) ProcessUEContextReleaseCommand(request *UEContextReleaseCommandRequest) (*UEContextReleaseCommandResponse, error) {
	log.Printf("AMF: Processing UE Context Release Command")

	response := &UEContextReleaseCommandResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleAMFHandler) ProcessUEContextReleaseComplete(request *UEContextReleaseCompleteRequest) (*UEContextReleaseCompleteResponse, error) {
	log.Printf("AMF: Processing UE Context Release Complete")

	response := &UEContextReleaseCompleteResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleAMFHandler) ProcessPDUSessionResourceSetup(request *PDUSessionResourceSetupRequest) (*PDUSessionResourceSetupResponse, error) {
	log.Printf("AMF: Processing PDU Session Resource Setup")

	response := &PDUSessionResourceSetupResponse{
		AMFUENGAPID: &ngapType.AMFUENGAPID{
			Value: 1,
		},
		RANUENGAPID: &ngapType.RANUENGAPID{
			Value: 1,
		},
		PDUSessionResourceSetupListSURes:         nil,
		PDUSessionResourceFailedToSetupListSURes: nil,
		CriticalityDiagnostics:                   nil,
	}

	return response, nil
}

func (h *ExampleAMFHandler) ProcessPDUSessionResourceRelease(request *PDUSessionResourceReleaseRequest) (*PDUSessionResourceReleaseResponse, error) {
	log.Printf("AMF: Processing PDU Session Resource Release")

	response := &PDUSessionResourceReleaseResponse{
		AMFUENGAPID: &ngapType.AMFUENGAPID{
			Value: 1,
		},
		RANUENGAPID: &ngapType.RANUENGAPID{
			Value: 1,
		},
		PDUSessionResourceReleasedListRelRes: nil,
		CriticalityDiagnostics:               nil,
	}

	return response, nil
}

func (h *ExampleAMFHandler) ProcessPDUSessionResourceModify(request *PDUSessionResourceModifyRequest) (*PDUSessionResourceModifyResponse, error) {
	log.Printf("AMF: Processing PDU Session Resource Modify")

	response := &PDUSessionResourceModifyResponse{
		AMFUENGAPID: &ngapType.AMFUENGAPID{
			Value: 1,
		},
		RANUENGAPID: &ngapType.RANUENGAPID{
			Value: 1,
		},
		PDUSessionResourceModifyListModRes:         nil,
		PDUSessionResourceFailedToModifyListModRes: nil,
		CriticalityDiagnostics:                     nil,
	}

	return response, nil
}

func (h *ExampleAMFHandler) ProcessPDUSessionResourceNotify(request *PDUSessionResourceNotifyRequest) (*PDUSessionResourceNotifyResponse, error) {
	log.Printf("AMF: Processing PDU Session Resource Notify")

	response := &PDUSessionResourceNotifyResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// gNB Handler implementations
// NG Setup 절차 (비활성화 - 내부 함수 호출에서는 불필요)
/*
func (h *ExampleGNBHandler) ProcessNGSetup(request *NGSetupRequest) (*NGSetupResponse, error) {
	log.Printf("gNB: Processing NG Setup Request")

	// Create response
	response := &NGSetupResponse{
		AMFName: &ngapType.AMFName{
			Value: "AMF",
		},
		ServedGUAMIList: &ngapType.ServedGUAMIList{
			List: []ngapType.ServedGUAMIItem{},
		},
		RelativeAMFCapacity: &ngapType.RelativeAMFCapacity{
			Value: 255,
		},
		PLMNSupportList: &ngapType.PLMNSupportList{
			List: []ngapType.PLMNSupportItem{},
		},
		CriticalityDiagnostics: nil,
	}

	return response, nil
}
*/

func (h *ExampleGNBHandler) ProcessInitialUEMessage(request *InitialUEMessageRequest) (*InitialUEMessageResponse, error) {
	log.Printf("gNB: Processing Initial UE Message")

	response := &InitialUEMessageResponse{
		AMFUENGAPID: &ngapType.AMFUENGAPID{
			Value: 1,
		},
		RANPagingPriority:      nil,
		NASPDU:                 nil,
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleGNBHandler) ProcessDownlinkNASTransport(request *DownlinkNASTransportRequest) (*DownlinkNASTransportResponse, error) {
	log.Printf("gNB: Processing Downlink NAS Transport")

	response := &DownlinkNASTransportResponse{
		RANPagingPriority:      nil,
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleGNBHandler) ProcessUplinkNASTransport(request *UplinkNASTransportRequest) (*UplinkNASTransportResponse, error) {
	log.Printf("gNB: Processing Uplink NAS Transport")

	response := &UplinkNASTransportResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleGNBHandler) ProcessInitialContextSetup(request *InitialContextSetupRequest) (*InitialContextSetupResponse, error) {
	log.Printf("gNB: Processing Initial Context Setup")

	response := &InitialContextSetupResponse{
		AMFUENGAPID: &ngapType.AMFUENGAPID{
			Value: 1,
		},
		RANUENGAPID: &ngapType.RANUENGAPID{
			Value: 1,
		},
		PDUSessionResourceSetupListCxtRes:         nil,
		PDUSessionResourceFailedToSetupListCxtRes: nil,
		CriticalityDiagnostics:                    nil,
	}

	return response, nil
}

func (h *ExampleGNBHandler) ProcessUEContextReleaseRequest(request *UEContextReleaseRequest) (*UEContextReleaseResponse, error) {
	log.Printf("gNB: Processing UE Context Release Request")

	response := &UEContextReleaseResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleGNBHandler) ProcessUEContextReleaseCommand(request *UEContextReleaseCommandRequest) (*UEContextReleaseCommandResponse, error) {
	log.Printf("gNB: Processing UE Context Release Command")

	response := &UEContextReleaseCommandResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleGNBHandler) ProcessUEContextReleaseComplete(request *UEContextReleaseCompleteRequest) (*UEContextReleaseCompleteResponse, error) {
	log.Printf("gNB: Processing UE Context Release Complete")

	response := &UEContextReleaseCompleteResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleGNBHandler) ProcessPDUSessionResourceSetup(request *PDUSessionResourceSetupRequest) (*PDUSessionResourceSetupResponse, error) {
	log.Printf("gNB: Processing PDU Session Resource Setup")

	response := &PDUSessionResourceSetupResponse{
		AMFUENGAPID: &ngapType.AMFUENGAPID{
			Value: 1,
		},
		RANUENGAPID: &ngapType.RANUENGAPID{
			Value: 1,
		},
		PDUSessionResourceSetupListSURes:         nil,
		PDUSessionResourceFailedToSetupListSURes: nil,
		CriticalityDiagnostics:                   nil,
	}

	return response, nil
}

func (h *ExampleGNBHandler) ProcessPDUSessionResourceRelease(request *PDUSessionResourceReleaseRequest) (*PDUSessionResourceReleaseResponse, error) {
	log.Printf("gNB: Processing PDU Session Resource Release")

	response := &PDUSessionResourceReleaseResponse{
		AMFUENGAPID: &ngapType.AMFUENGAPID{
			Value: 1,
		},
		RANUENGAPID: &ngapType.RANUENGAPID{
			Value: 1,
		},
		PDUSessionResourceReleasedListRelRes: nil,
		CriticalityDiagnostics:               nil,
	}

	return response, nil
}

func (h *ExampleGNBHandler) ProcessPDUSessionResourceModify(request *PDUSessionResourceModifyRequest) (*PDUSessionResourceModifyResponse, error) {
	log.Printf("gNB: Processing PDU Session Resource Modify")

	response := &PDUSessionResourceModifyResponse{
		AMFUENGAPID: &ngapType.AMFUENGAPID{
			Value: 1,
		},
		RANUENGAPID: &ngapType.RANUENGAPID{
			Value: 1,
		},
		PDUSessionResourceModifyListModRes:         nil,
		PDUSessionResourceFailedToModifyListModRes: nil,
		CriticalityDiagnostics:                     nil,
	}

	return response, nil
}

func (h *ExampleGNBHandler) ProcessPDUSessionResourceNotify(request *PDUSessionResourceNotifyRequest) (*PDUSessionResourceNotifyResponse, error) {
	log.Printf("gNB: Processing PDU Session Resource Notify")

	response := &PDUSessionResourceNotifyResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Example usage function
func ExampleUsage() {
	// Create handlers
	amfHandler := &ExampleAMFHandler{}
	gnbHandler := &ExampleGNBHandler{}

	// Create NGAP handler
	ngapHandler := NewNGAPHandler(amfHandler, gnbHandler)

	// Create context
	ctx := context.Background()

	// Example: NG Setup Request (비활성화 - 내부 함수 호출에서는 불필요)
	/*
		ngSetupRequest := &NGSetupRequest{
			GlobalRANNodeID: &ngapType.GlobalRANNodeID{
				GlobalRANNodeID: &ngapType.GlobalRANNodeIDChoice{
					GlobalGNBID: &ngapType.GlobalGNBID{
						PLMNIdentity: &ngapType.PLMNIdentity{
							Value: []byte{0x01, 0x02, 0x03},
						},
						GNBID: &ngapType.GNBID{
							GNBID: &ngapType.GNBIDChoice{
								GNBID: &ngapType.BitString{
									Value: []byte{0x01, 0x02, 0x03, 0x04},
									Len:   32,
								},
							},
						},
					},
				},
			},
			RANNodeName: &ngapType.RANNodeName{
				Value: "gNB-001",
			},
			SupportedTAList: &ngapType.SupportedTAList{
				List: []ngapType.SupportedTAItem{},
			},
			DefaultPagingDRX: &ngapType.DefaultPagingDRX{
				Value: ngapType.DefaultPagingDRXPresentV128,
			},
		}

		// Process NG Setup Request
		response, err := ngapHandler.HandleNGSetup(ctx, ngSetupRequest)
		if err != nil {
			log.Printf("Error handling NG Setup: %v", err)
			return
		}

		log.Printf("NG Setup Response: AMF Name = %s", response.AMFName.Value)
	*/

	// Example: Initial UE Message
	initialUEMessageRequest := &InitialUEMessageRequest{
		RANUENGAPID: &ngapType.RANUENGAPID{
			Value: 1,
		},
		NASPDU: &ngapType.NASPDU{
			Value: []byte{0x01, 0x02, 0x03, 0x04},
		},
		UserLocationInformation: nil,
		RRCEstablishmentCause: &ngapType.RRCEstablishmentCause{
			Value: ngapType.RRCEstablishmentCausePresentEmergency,
		},
		UEContextRequest: &ngapType.UEContextRequest{
			Value: ngapType.UEContextRequestPresentRequested,
		},
		AllowedNSSAI: nil,
	}

	// Process Initial UE Message
	initialUEResponse, err := ngapHandler.HandleInitialUEMessage(ctx, initialUEMessageRequest)
	if err != nil {
		log.Printf("Error handling Initial UE Message: %v", err)
		return
	}

	log.Printf("Initial UE Message Response: AMF UE NGAP ID = %d", initialUEResponse.AMFUENGAPID.Value)

	fmt.Println("NGAP API Example completed successfully!")
}

// Example implementations for new procedures in ExampleAMFHandler
func (h *ExampleAMFHandler) ProcessCellTrafficTrace(request *CellTrafficTraceRequest) (*CellTrafficTraceResponse, error) {
	log.Printf("AMF: Processing Cell Traffic Trace")

	response := &CellTrafficTraceResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Paging procedures
func (h *ExampleAMFHandler) ProcessPaging(request *PagingRequest) (*PagingResponse, error) {
	log.Printf("AMF: Processing Paging")

	response := &PagingResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Overload procedures
func (h *ExampleAMFHandler) ProcessOverloadStart(request *OverloadStartRequest) (*OverloadStartResponse, error) {
	log.Printf("AMF: Processing Overload Start")

	response := &OverloadStartResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleAMFHandler) ProcessOverloadStop(request *OverloadStopRequest) (*OverloadStopResponse, error) {
	log.Printf("AMF: Processing Overload Stop")

	response := &OverloadStopResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Trace procedures
func (h *ExampleAMFHandler) ProcessDeactivateTrace(request *DeactivateTraceRequest) (*DeactivateTraceResponse, error) {
	log.Printf("AMF: Processing Deactivate Trace")

	response := &DeactivateTraceResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleAMFHandler) ProcessTraceStart(request *TraceStartRequest) (*TraceStartResponse, error) {
	log.Printf("AMF: Processing Trace Start")

	response := &TraceStartResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleAMFHandler) ProcessTraceFailureIndication(request *TraceFailureIndicationRequest) (*TraceFailureIndicationResponse, error) {
	log.Printf("AMF: Processing Trace Failure Indication")

	response := &TraceFailureIndicationResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// PWS (Public Warning System) procedures
func (h *ExampleAMFHandler) ProcessWriteReplaceWarningRequest(request *WriteReplaceWarningRequest) (*WriteReplaceWarningResponse, error) {
	log.Printf("AMF: Processing Write Replace Warning Request")

	response := &WriteReplaceWarningResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleAMFHandler) ProcessPWSFailureIndication(request *PWSFailureIndicationRequest) (*PWSFailureIndicationResponse, error) {
	log.Printf("AMF: Processing PWS Failure Indication")

	response := &PWSFailureIndicationResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleAMFHandler) ProcessPWSRestartIndication(request *PWSRestartIndicationRequest) (*PWSRestartIndicationResponse, error) {
	log.Printf("AMF: Processing PWS Restart Indication")

	response := &PWSRestartIndicationResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// AMF Status procedures
func (h *ExampleAMFHandler) ProcessAMFStatusIndication(request *AMFStatusIndicationRequest) (*AMFStatusIndicationResponse, error) {
	log.Printf("AMF: Processing AMF Status Indication")

	response := &AMFStatusIndicationResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// UE TNLA Binding procedures
func (h *ExampleAMFHandler) ProcessUETNLABindingReleaseRequest(request *UETNLABindingReleaseRequest) (*UETNLABindingReleaseResponse, error) {
	log.Printf("AMF: Processing UE TNLA Binding Release Request")

	response := &UETNLABindingReleaseResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Reroute NAS procedures
func (h *ExampleAMFHandler) ProcessRerouteNASRequest(request *RerouteNASRequest) (*RerouteNASResponse, error) {
	log.Printf("AMF: Processing Reroute NAS Request")

	response := &RerouteNASResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Secondary RAT Data Usage procedures
func (h *ExampleAMFHandler) ProcessSecondaryRATDataUsageReport(request *SecondaryRATDataUsageReportRequest) (*SecondaryRATDataUsageReportResponse, error) {
	log.Printf("AMF: Processing Secondary RAT Data Usage Report")

	response := &SecondaryRATDataUsageReportResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Private Message procedures
func (h *ExampleAMFHandler) ProcessPrivateMessage(request *PrivateMessageRequest) (*PrivateMessageResponse, error) {
	log.Printf("AMF: Processing Private Message")

	response := &PrivateMessageResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Example implementations for new procedures in ExampleGNBHandler
func (h *ExampleGNBHandler) ProcessCellTrafficTrace(request *CellTrafficTraceRequest) (*CellTrafficTraceResponse, error) {
	log.Printf("gNB: Processing Cell Traffic Trace")

	response := &CellTrafficTraceResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Paging procedures
func (h *ExampleGNBHandler) ProcessPaging(request *PagingRequest) (*PagingResponse, error) {
	log.Printf("gNB: Processing Paging")

	response := &PagingResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Overload procedures
func (h *ExampleGNBHandler) ProcessOverloadStart(request *OverloadStartRequest) (*OverloadStartResponse, error) {
	log.Printf("gNB: Processing Overload Start")

	response := &OverloadStartResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleGNBHandler) ProcessOverloadStop(request *OverloadStopRequest) (*OverloadStopResponse, error) {
	log.Printf("gNB: Processing Overload Stop")

	response := &OverloadStopResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Trace procedures
func (h *ExampleGNBHandler) ProcessDeactivateTrace(request *DeactivateTraceRequest) (*DeactivateTraceResponse, error) {
	log.Printf("gNB: Processing Deactivate Trace")

	response := &DeactivateTraceResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleGNBHandler) ProcessTraceStart(request *TraceStartRequest) (*TraceStartResponse, error) {
	log.Printf("gNB: Processing Trace Start")

	response := &TraceStartResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleGNBHandler) ProcessTraceFailureIndication(request *TraceFailureIndicationRequest) (*TraceFailureIndicationResponse, error) {
	log.Printf("gNB: Processing Trace Failure Indication")

	response := &TraceFailureIndicationResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// PWS (Public Warning System) procedures
func (h *ExampleGNBHandler) ProcessWriteReplaceWarningRequest(request *WriteReplaceWarningRequest) (*WriteReplaceWarningResponse, error) {
	log.Printf("gNB: Processing Write Replace Warning Request")

	response := &WriteReplaceWarningResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleGNBHandler) ProcessPWSFailureIndication(request *PWSFailureIndicationRequest) (*PWSFailureIndicationResponse, error) {
	log.Printf("gNB: Processing PWS Failure Indication")

	response := &PWSFailureIndicationResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *ExampleGNBHandler) ProcessPWSRestartIndication(request *PWSRestartIndicationRequest) (*PWSRestartIndicationResponse, error) {
	log.Printf("gNB: Processing PWS Restart Indication")

	response := &PWSRestartIndicationResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// AMF Status procedures
func (h *ExampleGNBHandler) ProcessAMFStatusIndication(request *AMFStatusIndicationRequest) (*AMFStatusIndicationResponse, error) {
	log.Printf("gNB: Processing AMF Status Indication")

	response := &AMFStatusIndicationResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// UE TNLA Binding procedures
func (h *ExampleGNBHandler) ProcessUETNLABindingReleaseRequest(request *UETNLABindingReleaseRequest) (*UETNLABindingReleaseResponse, error) {
	log.Printf("gNB: Processing UE TNLA Binding Release Request")

	response := &UETNLABindingReleaseResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Reroute NAS procedures
func (h *ExampleGNBHandler) ProcessRerouteNASRequest(request *RerouteNASRequest) (*RerouteNASResponse, error) {
	log.Printf("gNB: Processing Reroute NAS Request")

	response := &RerouteNASResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Secondary RAT Data Usage procedures
func (h *ExampleGNBHandler) ProcessSecondaryRATDataUsageReport(request *SecondaryRATDataUsageReportRequest) (*SecondaryRATDataUsageReportResponse, error) {
	log.Printf("gNB: Processing Secondary RAT Data Usage Report")

	response := &SecondaryRATDataUsageReportResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Private Message procedures
func (h *ExampleGNBHandler) ProcessPrivateMessage(request *PrivateMessageRequest) (*PrivateMessageResponse, error) {
	log.Printf("gNB: Processing Private Message")

	response := &PrivateMessageResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}
