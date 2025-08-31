package ngap_api

import (
	"context"
	"log"
)

// NGAPHandlerImpl implements NGAPHandler interface
type NGAPHandlerImpl struct {
	// Add any dependencies here
	amfHandler AMFHandler
	gnbHandler GNBHandler
}

// AMFHandler represents the AMF side handler
type AMFHandler interface {
	// NG Setup procedures (비활성화 - 내부 함수 호출에서는 불필요)
	// ProcessNGSetup(request *NGSetupRequest) (*NGSetupResponse, error)
	// ProcessNGReset(request *NGResetRequest) (*NGResetResponse, error)
	// ProcessNGResetAcknowledge(request *NGResetAcknowledgeRequest) (*NGResetAcknowledgeResponse, error)

	// UE Context procedures
	ProcessInitialUEMessage(request *InitialUEMessageRequest) (*InitialUEMessageResponse, error)
	ProcessDownlinkNASTransport(request *DownlinkNASTransportRequest) (*DownlinkNASTransportResponse, error)
	ProcessUplinkNASTransport(request *UplinkNASTransportRequest) (*UplinkNASTransportResponse, error)
	ProcessInitialContextSetup(request *InitialContextSetupRequest) (*InitialContextSetupResponse, error)
	ProcessInitialContextSetupFailure(request *InitialContextSetupFailureRequest) (*InitialContextSetupFailureResponse, error)
	ProcessUEContextReleaseRequest(request *UEContextReleaseRequest) (*UEContextReleaseResponse, error)
	ProcessUEContextReleaseCommand(request *UEContextReleaseCommandRequest) (*UEContextReleaseCommandResponse, error)
	ProcessUEContextReleaseComplete(request *UEContextReleaseCompleteRequest) (*UEContextReleaseCompleteResponse, error)
	ProcessUEContextModificationRequest(request *UEContextModificationRequest) (*UEContextModificationResponse, error)
	ProcessUEContextModificationResponse(request *UEContextModificationResponseRequest) (*UEContextModificationResponseResponse, error)
	ProcessUEContextModificationFailure(request *UEContextModificationFailureRequest) (*UEContextModificationFailureResponse, error)

	// PDU Session procedures
	ProcessPDUSessionResourceSetup(request *PDUSessionResourceSetupRequest) (*PDUSessionResourceSetupResponse, error)
	ProcessPDUSessionResourceRelease(request *PDUSessionResourceReleaseRequest) (*PDUSessionResourceReleaseResponse, error)
	ProcessPDUSessionResourceModify(request *PDUSessionResourceModifyRequest) (*PDUSessionResourceModifyResponse, error)
	ProcessPDUSessionResourceModifyIndication(request *PDUSessionResourceModifyIndicationRequest) (*PDUSessionResourceModifyIndicationResponse, error)
	ProcessPDUSessionResourceNotify(request *PDUSessionResourceNotifyRequest) (*PDUSessionResourceNotifyResponse, error)

	// Handover procedures
	ProcessHandoverRequired(request *HandoverRequiredRequest) (*HandoverRequiredResponse, error)
	ProcessHandoverRequest(request *HandoverRequest) (*HandoverRequestResponse, error)
	ProcessHandoverRequestAcknowledge(request *HandoverRequestAcknowledgeRequest) (*HandoverRequestAcknowledgeResponse, error)
	ProcessHandoverFailure(request *HandoverFailureRequest) (*HandoverFailureResponse, error)
	ProcessHandoverNotify(request *HandoverNotifyRequest) (*HandoverNotifyResponse, error)
	ProcessHandoverCancel(request *HandoverCancelRequest) (*HandoverCancelResponse, error)
	ProcessHandoverCancelAcknowledge(request *HandoverCancelAcknowledgeRequest) (*HandoverCancelAcknowledgeResponse, error)

	// Path Switch procedures
	ProcessPathSwitchRequest(request *PathSwitchRequest) (*PathSwitchResponse, error)
	ProcessPathSwitchRequestAcknowledge(request *PathSwitchRequestAcknowledgeRequest) (*PathSwitchRequestAcknowledgeResponse, error)
	ProcessPathSwitchRequestFailure(request *PathSwitchRequestFailureRequest) (*PathSwitchRequestFailureResponse, error)

	// RRC procedures
	ProcessUERadioCapabilityCheckRequest(request *UERadioCapabilityCheckRequest) (*UERadioCapabilityCheckResponse, error)
	ProcessUERadioCapabilityCheckResponse(request *UERadioCapabilityCheckResponseRequest) (*UERadioCapabilityCheckResponseResponse, error)
	ProcessUERadioCapabilityInfoIndication(request *UERadioCapabilityInfoIndicationRequest) (*UERadioCapabilityInfoIndicationResponse, error)
	ProcessRRCInactiveTransitionReport(request *RRCInactiveTransitionReportRequest) (*RRCInactiveTransitionReportResponse, error)

	// Location procedures
	ProcessLocationReport(request *LocationReportRequest) (*LocationReportResponse, error)
	ProcessLocationReportingFailureIndication(request *LocationReportingFailureIndicationRequest) (*LocationReportingFailureIndicationResponse, error)

	// Configuration procedures
	ProcessRANConfigurationUpdate(request *RANConfigurationUpdateRequest) (*RANConfigurationUpdateResponse, error)
	ProcessRANConfigurationUpdateAcknowledge(request *RANConfigurationUpdateAcknowledgeRequest) (*RANConfigurationUpdateAcknowledgeResponse, error)
	ProcessRANConfigurationUpdateFailure(request *RANConfigurationUpdateFailureRequest) (*RANConfigurationUpdateFailureResponse, error)
	ProcessAMFConfigurationUpdate(request *AMFConfigurationUpdateRequest) (*AMFConfigurationUpdateResponse, error)
	ProcessAMFConfigurationUpdateAcknowledge(request *AMFConfigurationUpdateAcknowledgeRequest) (*AMFConfigurationUpdateAcknowledgeResponse, error)
	ProcessAMFConfigurationUpdateFailure(request *AMFConfigurationUpdateFailureRequest) (*AMFConfigurationUpdateFailureResponse, error)

	// Transport procedures
	ProcessUplinkRANStatusTransfer(request *UplinkRANStatusTransferRequest) (*UplinkRANStatusTransferResponse, error)
	ProcessUplinkRANConfigurationTransfer(request *UplinkRANConfigurationTransferRequest) (*UplinkRANConfigurationTransferResponse, error)
	ProcessUplinkUEAssociatedNRPPaTransport(request *UplinkUEAssociatedNRPPaTransportRequest) (*UplinkUEAssociatedNRPPaTransportResponse, error)
	ProcessUplinkNonUEAssociatedNRPPaTransport(request *UplinkNonUEAssociatedNRPPaTransportRequest) (*UplinkNonUEAssociatedNRPPaTransportResponse, error)
	ProcessDownlinkUEAssociatedNRPPaTransport(request *DownlinkUEAssociatedNRPPaTransportRequest) (*DownlinkUEAssociatedNRPPaTransportResponse, error)
	ProcessDownlinkNonUEAssociatedNRPPaTransport(request *DownlinkNonUEAssociatedNRPPaTransportRequest) (*DownlinkNonUEAssociatedNRPPaTransportResponse, error)

	// Paging procedures
	ProcessPaging(request *PagingRequest) (*PagingResponse, error)

	// Overload procedures
	ProcessOverloadStart(request *OverloadStartRequest) (*OverloadStartResponse, error)
	ProcessOverloadStop(request *OverloadStopRequest) (*OverloadStopResponse, error)

	// Trace procedures
	ProcessDeactivateTrace(request *DeactivateTraceRequest) (*DeactivateTraceResponse, error)
	ProcessTraceStart(request *TraceStartRequest) (*TraceStartResponse, error)
	ProcessTraceFailureIndication(request *TraceFailureIndicationRequest) (*TraceFailureIndicationResponse, error)

	// PWS (Public Warning System) procedures
	ProcessWriteReplaceWarningRequest(request *WriteReplaceWarningRequest) (*WriteReplaceWarningResponse, error)
	ProcessPWSFailureIndication(request *PWSFailureIndicationRequest) (*PWSFailureIndicationResponse, error)
	ProcessPWSRestartIndication(request *PWSRestartIndicationRequest) (*PWSRestartIndicationResponse, error)

	// AMF Status procedures
	ProcessAMFStatusIndication(request *AMFStatusIndicationRequest) (*AMFStatusIndicationResponse, error)

	// UE TNLA Binding procedures
	ProcessUETNLABindingReleaseRequest(request *UETNLABindingReleaseRequest) (*UETNLABindingReleaseResponse, error)

	// Reroute NAS procedures
	ProcessRerouteNASRequest(request *RerouteNASRequest) (*RerouteNASResponse, error)

	// Secondary RAT Data Usage procedures
	ProcessSecondaryRATDataUsageReport(request *SecondaryRATDataUsageReportRequest) (*SecondaryRATDataUsageReportResponse, error)

	// Private Message procedures
	ProcessPrivateMessage(request *PrivateMessageRequest) (*PrivateMessageResponse, error)

	// Other procedures
	ProcessNASNonDeliveryIndication(request *NASNonDeliveryIndicationRequest) (*NASNonDeliveryIndicationResponse, error)
	ProcessErrorIndication(request *ErrorIndicationRequest) (*ErrorIndicationResponse, error)
	ProcessCellTrafficTrace(request *CellTrafficTraceRequest) (*CellTrafficTraceResponse, error)
}

// GNBHandler represents the gNB side handler
type GNBHandler interface {
	// NG Setup procedures (비활성화 - 내부 함수 호출에서는 불필요)
	// ProcessNGSetup(request *NGSetupRequest) (*NGSetupResponse, error)
	// ProcessNGReset(request *NGResetRequest) (*NGResetResponse, error)
	// ProcessNGResetAcknowledge(request *NGResetAcknowledgeRequest) (*NGResetAcknowledgeResponse, error)

	// UE Context procedures
	ProcessInitialUEMessage(request *InitialUEMessageRequest) (*InitialUEMessageResponse, error)
	ProcessDownlinkNASTransport(request *DownlinkNASTransportRequest) (*DownlinkNASTransportResponse, error)
	ProcessUplinkNASTransport(request *UplinkNASTransportRequest) (*UplinkNASTransportResponse, error)
	ProcessInitialContextSetup(request *InitialContextSetupRequest) (*InitialContextSetupResponse, error)
	ProcessInitialContextSetupFailure(request *InitialContextSetupFailureRequest) (*InitialContextSetupFailureResponse, error)
	ProcessUEContextReleaseRequest(request *UEContextReleaseRequest) (*UEContextReleaseResponse, error)
	ProcessUEContextReleaseCommand(request *UEContextReleaseCommandRequest) (*UEContextReleaseCommandResponse, error)
	ProcessUEContextReleaseComplete(request *UEContextReleaseCompleteRequest) (*UEContextReleaseCompleteResponse, error)
	ProcessUEContextModificationRequest(request *UEContextModificationRequest) (*UEContextModificationResponse, error)
	ProcessUEContextModificationResponse(request *UEContextModificationResponseRequest) (*UEContextModificationResponseResponse, error)
	ProcessUEContextModificationFailure(request *UEContextModificationFailureRequest) (*UEContextModificationFailureResponse, error)

	// PDU Session procedures
	ProcessPDUSessionResourceSetup(request *PDUSessionResourceSetupRequest) (*PDUSessionResourceSetupResponse, error)
	ProcessPDUSessionResourceRelease(request *PDUSessionResourceReleaseRequest) (*PDUSessionResourceReleaseResponse, error)
	ProcessPDUSessionResourceModify(request *PDUSessionResourceModifyRequest) (*PDUSessionResourceModifyResponse, error)
	ProcessPDUSessionResourceModifyIndication(request *PDUSessionResourceModifyIndicationRequest) (*PDUSessionResourceModifyIndicationResponse, error)
	ProcessPDUSessionResourceNotify(request *PDUSessionResourceNotifyRequest) (*PDUSessionResourceNotifyResponse, error)

	// Handover procedures
	ProcessHandoverRequired(request *HandoverRequiredRequest) (*HandoverRequiredResponse, error)
	ProcessHandoverRequest(request *HandoverRequest) (*HandoverRequestResponse, error)
	ProcessHandoverRequestAcknowledge(request *HandoverRequestAcknowledgeRequest) (*HandoverRequestAcknowledgeResponse, error)
	ProcessHandoverFailure(request *HandoverFailureRequest) (*HandoverFailureResponse, error)
	ProcessHandoverNotify(request *HandoverNotifyRequest) (*HandoverNotifyResponse, error)
	ProcessHandoverCancel(request *HandoverCancelRequest) (*HandoverCancelResponse, error)
	ProcessHandoverCancelAcknowledge(request *HandoverCancelAcknowledgeRequest) (*HandoverCancelAcknowledgeResponse, error)

	// Path Switch procedures
	ProcessPathSwitchRequest(request *PathSwitchRequest) (*PathSwitchResponse, error)
	ProcessPathSwitchRequestAcknowledge(request *PathSwitchRequestAcknowledgeRequest) (*PathSwitchRequestAcknowledgeResponse, error)
	ProcessPathSwitchRequestFailure(request *PathSwitchRequestFailureRequest) (*PathSwitchRequestFailureResponse, error)

	// RRC procedures
	ProcessUERadioCapabilityCheckRequest(request *UERadioCapabilityCheckRequest) (*UERadioCapabilityCheckResponse, error)
	ProcessUERadioCapabilityCheckResponse(request *UERadioCapabilityCheckResponseRequest) (*UERadioCapabilityCheckResponseResponse, error)
	ProcessUERadioCapabilityInfoIndication(request *UERadioCapabilityInfoIndicationRequest) (*UERadioCapabilityInfoIndicationResponse, error)
	ProcessRRCInactiveTransitionReport(request *RRCInactiveTransitionReportRequest) (*RRCInactiveTransitionReportResponse, error)

	// Location procedures
	ProcessLocationReport(request *LocationReportRequest) (*LocationReportResponse, error)
	ProcessLocationReportingFailureIndication(request *LocationReportingFailureIndicationRequest) (*LocationReportingFailureIndicationResponse, error)

	// Configuration procedures
	ProcessRANConfigurationUpdate(request *RANConfigurationUpdateRequest) (*RANConfigurationUpdateResponse, error)
	ProcessRANConfigurationUpdateAcknowledge(request *RANConfigurationUpdateAcknowledgeRequest) (*RANConfigurationUpdateAcknowledgeResponse, error)
	ProcessRANConfigurationUpdateFailure(request *RANConfigurationUpdateFailureRequest) (*RANConfigurationUpdateFailureResponse, error)
	ProcessAMFConfigurationUpdate(request *AMFConfigurationUpdateRequest) (*AMFConfigurationUpdateResponse, error)
	ProcessAMFConfigurationUpdateAcknowledge(request *AMFConfigurationUpdateAcknowledgeRequest) (*AMFConfigurationUpdateAcknowledgeResponse, error)
	ProcessAMFConfigurationUpdateFailure(request *AMFConfigurationUpdateFailureRequest) (*AMFConfigurationUpdateFailureResponse, error)

	// Transport procedures
	ProcessUplinkRANStatusTransfer(request *UplinkRANStatusTransferRequest) (*UplinkRANStatusTransferResponse, error)
	ProcessUplinkRANConfigurationTransfer(request *UplinkRANConfigurationTransferRequest) (*UplinkRANConfigurationTransferResponse, error)
	ProcessUplinkUEAssociatedNRPPaTransport(request *UplinkUEAssociatedNRPPaTransportRequest) (*UplinkUEAssociatedNRPPaTransportResponse, error)
	ProcessUplinkNonUEAssociatedNRPPaTransport(request *UplinkNonUEAssociatedNRPPaTransportRequest) (*UplinkNonUEAssociatedNRPPaTransportResponse, error)
	ProcessDownlinkUEAssociatedNRPPaTransport(request *DownlinkUEAssociatedNRPPaTransportRequest) (*DownlinkUEAssociatedNRPPaTransportResponse, error)
	ProcessDownlinkNonUEAssociatedNRPPaTransport(request *DownlinkNonUEAssociatedNRPPaTransportRequest) (*DownlinkNonUEAssociatedNRPPaTransportResponse, error)

	// Paging procedures
	ProcessPaging(request *PagingRequest) (*PagingResponse, error)

	// Overload procedures
	ProcessOverloadStart(request *OverloadStartRequest) (*OverloadStartResponse, error)
	ProcessOverloadStop(request *OverloadStopRequest) (*OverloadStopResponse, error)

	// Trace procedures
	ProcessDeactivateTrace(request *DeactivateTraceRequest) (*DeactivateTraceResponse, error)
	ProcessTraceStart(request *TraceStartRequest) (*TraceStartResponse, error)
	ProcessTraceFailureIndication(request *TraceFailureIndicationRequest) (*TraceFailureIndicationResponse, error)

	// PWS (Public Warning System) procedures
	ProcessWriteReplaceWarningRequest(request *WriteReplaceWarningRequest) (*WriteReplaceWarningResponse, error)
	ProcessPWSFailureIndication(request *PWSFailureIndicationRequest) (*PWSFailureIndicationResponse, error)
	ProcessPWSRestartIndication(request *PWSRestartIndicationRequest) (*PWSRestartIndicationResponse, error)

	// AMF Status procedures
	ProcessAMFStatusIndication(request *AMFStatusIndicationRequest) (*AMFStatusIndicationResponse, error)

	// UE TNLA Binding procedures
	ProcessUETNLABindingReleaseRequest(request *UETNLABindingReleaseRequest) (*UETNLABindingReleaseResponse, error)

	// Reroute NAS procedures
	ProcessRerouteNASRequest(request *RerouteNASRequest) (*RerouteNASResponse, error)

	// Secondary RAT Data Usage procedures
	ProcessSecondaryRATDataUsageReport(request *SecondaryRATDataUsageReportRequest) (*SecondaryRATDataUsageReportResponse, error)

	// Private Message procedures
	ProcessPrivateMessage(request *PrivateMessageRequest) (*PrivateMessageResponse, error)

	// Other procedures
	ProcessNASNonDeliveryIndication(request *NASNonDeliveryIndicationRequest) (*NASNonDeliveryIndicationResponse, error)
	ProcessErrorIndication(request *ErrorIndicationRequest) (*ErrorIndicationResponse, error)
	ProcessCellTrafficTrace(request *CellTrafficTraceRequest) (*CellTrafficTraceResponse, error)
}

// NewNGAPHandler creates a new NGAP handler
func NewNGAPHandler(amfHandler AMFHandler, gnbHandler GNBHandler) *NGAPHandlerImpl {
	return &NGAPHandlerImpl{
		amfHandler: amfHandler,
		gnbHandler: gnbHandler,
	}
}

// HandleNGSetup implements NGAPHandler.HandleNGSetup (비활성화 - 내부 함수 호출에서는 불필요)
/*
func (h *NGAPHandlerImpl) HandleNGSetup(ctx context.Context, request *NGSetupRequest) (*NGSetupResponse, error) {
	log.Printf("Handling NG Setup Request")

	// Validate request
	if request == nil {
		return nil, &NGAPError{
			Code:    ErrorCodeInvalidRequest,
			Message: "NGSetup request is nil",
		}
	}

	// Route to appropriate handler based on context
	if h.amfHandler != nil {
		return h.amfHandler.ProcessNGSetup(request)
	} else if h.gnbHandler != nil {
		return h.gnbHandler.ProcessNGSetup(request)
	}

	return nil, &NGAPError{
		Code:    ErrorCodeInternalError,
		Message: "No handler available for NGSetup",
	}
}
*/

// HandleInitialUEMessage implements NGAPHandler.HandleInitialUEMessage
func (h *NGAPHandlerImpl) HandleInitialUEMessage(ctx context.Context, request *InitialUEMessageRequest) (*InitialUEMessageResponse, error) {
	log.Printf("Handling Initial UE Message")

	// Validate request
	if request == nil {
		return nil, &NGAPError{
			Code:    ErrorCodeInvalidRequest,
			Message: "InitialUEMessage request is nil",
		}
	}

	// Route to appropriate handler based on context
	if h.amfHandler != nil {
		return h.amfHandler.ProcessInitialUEMessage(request)
	} else if h.gnbHandler != nil {
		return h.gnbHandler.ProcessInitialUEMessage(request)
	}

	return nil, &NGAPError{
		Code:    ErrorCodeInternalError,
		Message: "No handler available for InitialUEMessage",
	}
}

// HandleDownlinkNASTransport implements NGAPHandler.HandleDownlinkNASTransport
func (h *NGAPHandlerImpl) HandleDownlinkNASTransport(ctx context.Context, request *DownlinkNASTransportRequest) (*DownlinkNASTransportResponse, error) {
	log.Printf("Handling Downlink NAS Transport")

	// Validate request
	if request == nil {
		return nil, &NGAPError{
			Code:    ErrorCodeInvalidRequest,
			Message: "DownlinkNASTransport request is nil",
		}
	}

	// Route to appropriate handler based on context
	if h.amfHandler != nil {
		return h.amfHandler.ProcessDownlinkNASTransport(request)
	} else if h.gnbHandler != nil {
		return h.gnbHandler.ProcessDownlinkNASTransport(request)
	}

	return nil, &NGAPError{
		Code:    ErrorCodeInternalError,
		Message: "No handler available for DownlinkNASTransport",
	}
}

// HandleUplinkNASTransport implements NGAPHandler.HandleUplinkNASTransport
func (h *NGAPHandlerImpl) HandleUplinkNASTransport(ctx context.Context, request *UplinkNASTransportRequest) (*UplinkNASTransportResponse, error) {
	log.Printf("Handling Uplink NAS Transport")

	// Validate request
	if request == nil {
		return nil, &NGAPError{
			Code:    ErrorCodeInvalidRequest,
			Message: "UplinkNASTransport request is nil",
		}
	}

	// Route to appropriate handler based on context
	if h.amfHandler != nil {
		return h.amfHandler.ProcessUplinkNASTransport(request)
	} else if h.gnbHandler != nil {
		return h.gnbHandler.ProcessUplinkNASTransport(request)
	}

	return nil, &NGAPError{
		Code:    ErrorCodeInternalError,
		Message: "No handler available for UplinkNASTransport",
	}
}

// HandleInitialContextSetup implements NGAPHandler.HandleInitialContextSetup
func (h *NGAPHandlerImpl) HandleInitialContextSetup(ctx context.Context, request *InitialContextSetupRequest) (*InitialContextSetupResponse, error) {
	log.Printf("Handling Initial Context Setup")

	// Validate request
	if request == nil {
		return nil, &NGAPError{
			Code:    ErrorCodeInvalidRequest,
			Message: "InitialContextSetup request is nil",
		}
	}

	// Route to appropriate handler based on context
	if h.amfHandler != nil {
		return h.amfHandler.ProcessInitialContextSetup(request)
	} else if h.gnbHandler != nil {
		return h.gnbHandler.ProcessInitialContextSetup(request)
	}

	return nil, &NGAPError{
		Code:    ErrorCodeInternalError,
		Message: "No handler available for InitialContextSetup",
	}
}

// HandleUEContextReleaseRequest implements NGAPHandler.HandleUEContextReleaseRequest
func (h *NGAPHandlerImpl) HandleUEContextReleaseRequest(ctx context.Context, request *UEContextReleaseRequest) (*UEContextReleaseResponse, error) {
	log.Printf("Handling UE Context Release Request")

	// Validate request
	if request == nil {
		return nil, &NGAPError{
			Code:    ErrorCodeInvalidRequest,
			Message: "UEContextReleaseRequest request is nil",
		}
	}

	// Route to appropriate handler based on context
	if h.amfHandler != nil {
		return h.amfHandler.ProcessUEContextReleaseRequest(request)
	} else if h.gnbHandler != nil {
		return h.gnbHandler.ProcessUEContextReleaseRequest(request)
	}

	return nil, &NGAPError{
		Code:    ErrorCodeInternalError,
		Message: "No handler available for UEContextReleaseRequest",
	}
}

// HandleUEContextReleaseCommand implements NGAPHandler.HandleUEContextReleaseCommand
func (h *NGAPHandlerImpl) HandleUEContextReleaseCommand(ctx context.Context, request *UEContextReleaseCommandRequest) (*UEContextReleaseCommandResponse, error) {
	log.Printf("Handling UE Context Release Command")

	// Validate request
	if request == nil {
		return nil, &NGAPError{
			Code:    ErrorCodeInvalidRequest,
			Message: "UEContextReleaseCommand request is nil",
		}
	}

	// Route to appropriate handler based on context
	if h.amfHandler != nil {
		return h.amfHandler.ProcessUEContextReleaseCommand(request)
	} else if h.gnbHandler != nil {
		return h.gnbHandler.ProcessUEContextReleaseCommand(request)
	}

	return nil, &NGAPError{
		Code:    ErrorCodeInternalError,
		Message: "No handler available for UEContextReleaseCommand",
	}
}

// HandleUEContextReleaseComplete implements NGAPHandler.HandleUEContextReleaseComplete
func (h *NGAPHandlerImpl) HandleUEContextReleaseComplete(ctx context.Context, request *UEContextReleaseCompleteRequest) (*UEContextReleaseCompleteResponse, error) {
	log.Printf("Handling UE Context Release Complete")

	// Validate request
	if request == nil {
		return nil, &NGAPError{
			Code:    ErrorCodeInvalidRequest,
			Message: "UEContextReleaseComplete request is nil",
		}
	}

	// Route to appropriate handler based on context
	if h.amfHandler != nil {
		return h.amfHandler.ProcessUEContextReleaseComplete(request)
	} else if h.gnbHandler != nil {
		return h.gnbHandler.ProcessUEContextReleaseComplete(request)
	}

	return nil, &NGAPError{
		Code:    ErrorCodeInternalError,
		Message: "No handler available for UEContextReleaseComplete",
	}
}

// HandlePDUSessionResourceSetup implements NGAPHandler.HandlePDUSessionResourceSetup
func (h *NGAPHandlerImpl) HandlePDUSessionResourceSetup(ctx context.Context, request *PDUSessionResourceSetupRequest) (*PDUSessionResourceSetupResponse, error) {
	log.Printf("Handling PDU Session Resource Setup")

	// Validate request
	if request == nil {
		return nil, &NGAPError{
			Code:    ErrorCodeInvalidRequest,
			Message: "PDUSessionResourceSetup request is nil",
		}
	}

	// Route to appropriate handler based on context
	if h.amfHandler != nil {
		return h.amfHandler.ProcessPDUSessionResourceSetup(request)
	} else if h.gnbHandler != nil {
		return h.gnbHandler.ProcessPDUSessionResourceSetup(request)
	}

	return nil, &NGAPError{
		Code:    ErrorCodeInternalError,
		Message: "No handler available for PDUSessionResourceSetup",
	}
}

// HandlePDUSessionResourceRelease implements NGAPHandler.HandlePDUSessionResourceRelease
func (h *NGAPHandlerImpl) HandlePDUSessionResourceRelease(ctx context.Context, request *PDUSessionResourceReleaseRequest) (*PDUSessionResourceReleaseResponse, error) {
	log.Printf("Handling PDU Session Resource Release")

	// Validate request
	if request == nil {
		return nil, &NGAPError{
			Code:    ErrorCodeInvalidRequest,
			Message: "PDUSessionResourceRelease request is nil",
		}
	}

	// Route to appropriate handler based on context
	if h.amfHandler != nil {
		return h.amfHandler.ProcessPDUSessionResourceRelease(request)
	} else if h.gnbHandler != nil {
		return h.gnbHandler.ProcessPDUSessionResourceRelease(request)
	}

	return nil, &NGAPError{
		Code:    ErrorCodeInternalError,
		Message: "No handler available for PDUSessionResourceRelease",
	}
}

// HandlePDUSessionResourceModify implements NGAPHandler.HandlePDUSessionResourceModify
func (h *NGAPHandlerImpl) HandlePDUSessionResourceModify(ctx context.Context, request *PDUSessionResourceModifyRequest) (*PDUSessionResourceModifyResponse, error) {
	log.Printf("Handling PDU Session Resource Modify")

	// Validate request
	if request == nil {
		return nil, &NGAPError{
			Code:    ErrorCodeInvalidRequest,
			Message: "PDUSessionResourceModify request is nil",
		}
	}

	// Route to appropriate handler based on context
	if h.amfHandler != nil {
		return h.amfHandler.ProcessPDUSessionResourceModify(request)
	} else if h.gnbHandler != nil {
		return h.gnbHandler.ProcessPDUSessionResourceModify(request)
	}

	return nil, &NGAPError{
		Code:    ErrorCodeInternalError,
		Message: "No handler available for PDUSessionResourceModify",
	}
}

// HandlePDUSessionResourceNotify implements NGAPHandler.HandlePDUSessionResourceNotify
func (h *NGAPHandlerImpl) HandlePDUSessionResourceNotify(ctx context.Context, request *PDUSessionResourceNotifyRequest) (*PDUSessionResourceNotifyResponse, error) {
	log.Printf("Handling PDU Session Resource Notify")

	// Validate request
	if request == nil {
		return nil, &NGAPError{
			Code:    ErrorCodeInvalidRequest,
			Message: "PDUSessionResourceNotify request is nil",
		}
	}

	// Route to appropriate handler based on context
	if h.amfHandler != nil {
		return h.amfHandler.ProcessPDUSessionResourceNotify(request)
	} else if h.gnbHandler != nil {
		return h.gnbHandler.ProcessPDUSessionResourceNotify(request)
	}

	return nil, &NGAPError{
		Code:    ErrorCodeInternalError,
		Message: "No handler available for PDUSessionResourceNotify",
	}
}

// Helper function to create a default response (비활성화 - 내부 함수 호출에서는 불필요)
/*
func createDefaultResponse() *NGSetupResponse {
	return &NGSetupResponse{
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
}
*/

// Paging procedures
func (h *NGAPHandlerImpl) HandlePaging(ctx context.Context, request *PagingRequest) (*PagingResponse, error) {
	if request == nil {
		return nil, &NGAPError{Code: ErrorCodeInvalidRequest, Message: "Request cannot be nil"}
	}

	log.Printf("Handling Paging")

	// Route to appropriate handler based on context
	// For now, route to AMF handler as default
	if h.amfHandler != nil {
		return h.amfHandler.ProcessPaging(request)
	}

	return &PagingResponse{
		CriticalityDiagnostics: nil,
	}, nil
}

// Overload procedures
func (h *NGAPHandlerImpl) HandleOverloadStart(ctx context.Context, request *OverloadStartRequest) (*OverloadStartResponse, error) {
	if request == nil {
		return nil, &NGAPError{Code: ErrorCodeInvalidRequest, Message: "Request cannot be nil"}
	}

	log.Printf("Handling Overload Start")

	// Route to appropriate handler based on context
	// For now, route to AMF handler as default
	if h.amfHandler != nil {
		return h.amfHandler.ProcessOverloadStart(request)
	}

	return &OverloadStartResponse{
		CriticalityDiagnostics: nil,
	}, nil
}

func (h *NGAPHandlerImpl) HandleOverloadStop(ctx context.Context, request *OverloadStopRequest) (*OverloadStopResponse, error) {
	if request == nil {
		return nil, &NGAPError{Code: ErrorCodeInvalidRequest, Message: "Request cannot be nil"}
	}

	log.Printf("Handling Overload Stop")

	// Route to appropriate handler based on context
	// For now, route to AMF handler as default
	if h.amfHandler != nil {
		return h.amfHandler.ProcessOverloadStop(request)
	}

	return &OverloadStopResponse{
		CriticalityDiagnostics: nil,
	}, nil
}

// Trace procedures
func (h *NGAPHandlerImpl) HandleDeactivateTrace(ctx context.Context, request *DeactivateTraceRequest) (*DeactivateTraceResponse, error) {
	if request == nil {
		return nil, &NGAPError{Code: ErrorCodeInvalidRequest, Message: "Request cannot be nil"}
	}

	log.Printf("Handling Deactivate Trace")

	// Route to appropriate handler based on context
	// For now, route to AMF handler as default
	if h.amfHandler != nil {
		return h.amfHandler.ProcessDeactivateTrace(request)
	}

	return &DeactivateTraceResponse{
		CriticalityDiagnostics: nil,
	}, nil
}

func (h *NGAPHandlerImpl) HandleTraceStart(ctx context.Context, request *TraceStartRequest) (*TraceStartResponse, error) {
	if request == nil {
		return nil, &NGAPError{Code: ErrorCodeInvalidRequest, Message: "Request cannot be nil"}
	}

	log.Printf("Handling Trace Start")

	// Route to appropriate handler based on context
	// For now, route to AMF handler as default
	if h.amfHandler != nil {
		return h.amfHandler.ProcessTraceStart(request)
	}

	return &TraceStartResponse{
		CriticalityDiagnostics: nil,
	}, nil
}

func (h *NGAPHandlerImpl) HandleTraceFailureIndication(ctx context.Context, request *TraceFailureIndicationRequest) (*TraceFailureIndicationResponse, error) {
	if request == nil {
		return nil, &NGAPError{Code: ErrorCodeInvalidRequest, Message: "Request cannot be nil"}
	}

	log.Printf("Handling Trace Failure Indication")

	// Route to appropriate handler based on context
	// For now, route to AMF handler as default
	if h.amfHandler != nil {
		return h.amfHandler.ProcessTraceFailureIndication(request)
	}

	return &TraceFailureIndicationResponse{
		CriticalityDiagnostics: nil,
	}, nil
}

// PWS (Public Warning System) procedures
func (h *NGAPHandlerImpl) HandleWriteReplaceWarningRequest(ctx context.Context, request *WriteReplaceWarningRequest) (*WriteReplaceWarningResponse, error) {
	if request == nil {
		return nil, &NGAPError{Code: ErrorCodeInvalidRequest, Message: "Request cannot be nil"}
	}

	log.Printf("Handling Write Replace Warning Request")

	// Route to appropriate handler based on context
	// For now, route to AMF handler as default
	if h.amfHandler != nil {
		return h.amfHandler.ProcessWriteReplaceWarningRequest(request)
	}

	return &WriteReplaceWarningResponse{
		CriticalityDiagnostics: nil,
	}, nil
}

func (h *NGAPHandlerImpl) HandlePWSFailureIndication(ctx context.Context, request *PWSFailureIndicationRequest) (*PWSFailureIndicationResponse, error) {
	if request == nil {
		return nil, &NGAPError{Code: ErrorCodeInvalidRequest, Message: "Request cannot be nil"}
	}

	log.Printf("Handling PWS Failure Indication")

	// Route to appropriate handler based on context
	// For now, route to AMF handler as default
	if h.amfHandler != nil {
		return h.amfHandler.ProcessPWSFailureIndication(request)
	}

	return &PWSFailureIndicationResponse{
		CriticalityDiagnostics: nil,
	}, nil
}

func (h *NGAPHandlerImpl) HandlePWSRestartIndication(ctx context.Context, request *PWSRestartIndicationRequest) (*PWSRestartIndicationResponse, error) {
	if request == nil {
		return nil, &NGAPError{Code: ErrorCodeInvalidRequest, Message: "Request cannot be nil"}
	}

	log.Printf("Handling PWS Restart Indication")

	// Route to appropriate handler based on context
	// For now, route to AMF handler as default
	if h.amfHandler != nil {
		return h.amfHandler.ProcessPWSRestartIndication(request)
	}

	return &PWSRestartIndicationResponse{
		CriticalityDiagnostics: nil,
	}, nil
}

// AMF Status procedures
func (h *NGAPHandlerImpl) HandleAMFStatusIndication(ctx context.Context, request *AMFStatusIndicationRequest) (*AMFStatusIndicationResponse, error) {
	if request == nil {
		return nil, &NGAPError{Code: ErrorCodeInvalidRequest, Message: "Request cannot be nil"}
	}

	log.Printf("Handling AMF Status Indication")

	// Route to appropriate handler based on context
	// For now, route to AMF handler as default
	if h.amfHandler != nil {
		return h.amfHandler.ProcessAMFStatusIndication(request)
	}

	return &AMFStatusIndicationResponse{
		CriticalityDiagnostics: nil,
	}, nil
}

// UE TNLA Binding procedures
func (h *NGAPHandlerImpl) HandleUETNLABindingReleaseRequest(ctx context.Context, request *UETNLABindingReleaseRequest) (*UETNLABindingReleaseResponse, error) {
	if request == nil {
		return nil, &NGAPError{Code: ErrorCodeInvalidRequest, Message: "Request cannot be nil"}
	}

	log.Printf("Handling UE TNLA Binding Release Request")

	// Route to appropriate handler based on context
	// For now, route to AMF handler as default
	if h.amfHandler != nil {
		return h.amfHandler.ProcessUETNLABindingReleaseRequest(request)
	}

	return &UETNLABindingReleaseResponse{
		CriticalityDiagnostics: nil,
	}, nil
}

// Reroute NAS procedures
func (h *NGAPHandlerImpl) HandleRerouteNASRequest(ctx context.Context, request *RerouteNASRequest) (*RerouteNASResponse, error) {
	if request == nil {
		return nil, &NGAPError{Code: ErrorCodeInvalidRequest, Message: "Request cannot be nil"}
	}

	log.Printf("Handling Reroute NAS Request")

	// Route to appropriate handler based on context
	// For now, route to AMF handler as default
	if h.amfHandler != nil {
		return h.amfHandler.ProcessRerouteNASRequest(request)
	}

	return &RerouteNASResponse{
		CriticalityDiagnostics: nil,
	}, nil
}

// Secondary RAT Data Usage procedures
func (h *NGAPHandlerImpl) HandleSecondaryRATDataUsageReport(ctx context.Context, request *SecondaryRATDataUsageReportRequest) (*SecondaryRATDataUsageReportResponse, error) {
	if request == nil {
		return nil, &NGAPError{Code: ErrorCodeInvalidRequest, Message: "Request cannot be nil"}
	}

	log.Printf("Handling Secondary RAT Data Usage Report")

	// Route to appropriate handler based on context
	// For now, route to AMF handler as default
	if h.amfHandler != nil {
		return h.amfHandler.ProcessSecondaryRATDataUsageReport(request)
	}

	return &SecondaryRATDataUsageReportResponse{
		CriticalityDiagnostics: nil,
	}, nil
}

// Private Message procedures
func (h *NGAPHandlerImpl) HandlePrivateMessage(ctx context.Context, request *PrivateMessageRequest) (*PrivateMessageResponse, error) {
	if request == nil {
		return nil, &NGAPError{Code: ErrorCodeInvalidRequest, Message: "Request cannot be nil"}
	}

	log.Printf("Handling Private Message")

	// Route to appropriate handler based on context
	// For now, route to AMF handler as default
	if h.amfHandler != nil {
		return h.amfHandler.ProcessPrivateMessage(request)
	}

	return &PrivateMessageResponse{
		CriticalityDiagnostics: nil,
	}, nil
}
