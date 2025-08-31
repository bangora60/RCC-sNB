package ngap_api

import (
	"context"
	"fmt"

	"github.com/omec-project/ngap/ngapType"
)

// NGAPProcedureType defines the type of NGAP procedure
type NGAPProcedureType int

const (
	// NG Setup procedures (비활성화 - 내부 함수 호출에서는 불필요)
	// ProcedureNGSetupRequest NGAPProcedureType = iota
	// ProcedureNGSetupResponse
	// ProcedureNGSetupFailure
	// ProcedureNGReset
	// ProcedureNGResetAcknowledge

	// UE Context procedures
	ProcedureInitialUEMessage NGAPProcedureType = iota
	ProcedureDownlinkNASTransport
	ProcedureUplinkNASTransport
	ProcedureInitialContextSetupRequest
	ProcedureInitialContextSetupResponse
	ProcedureInitialContextSetupFailure
	ProcedureUEContextReleaseRequest
	ProcedureUEContextReleaseCommand
	ProcedureUEContextReleaseComplete
	ProcedureUEContextModificationRequest
	ProcedureUEContextModificationResponse
	ProcedureUEContextModificationFailure

	// PDU Session procedures
	ProcedurePDUSessionResourceSetupRequest
	ProcedurePDUSessionResourceSetupResponse
	ProcedurePDUSessionResourceReleaseCommand
	ProcedurePDUSessionResourceReleaseResponse
	ProcedurePDUSessionResourceModifyRequest
	ProcedurePDUSessionResourceModifyResponse
	ProcedurePDUSessionResourceModifyIndication
	ProcedurePDUSessionResourceNotify

	// Handover procedures
	ProcedureHandoverRequired
	ProcedureHandoverRequest
	ProcedureHandoverRequestAcknowledge
	ProcedureHandoverFailure
	ProcedureHandoverNotify
	ProcedureHandoverCancel
	ProcedureHandoverCancelAcknowledge

	// Path Switch procedures
	ProcedurePathSwitchRequest
	ProcedurePathSwitchRequestAcknowledge
	ProcedurePathSwitchRequestFailure

	// RRC procedures
	ProcedureUERadioCapabilityCheckRequest
	ProcedureUERadioCapabilityCheckResponse
	ProcedureUERadioCapabilityInfoIndication
	ProcedureRRCInactiveTransitionReport

	// Location procedures
	ProcedureLocationReport
	ProcedureLocationReportingFailureIndication

	// Configuration procedures
	ProcedureRANConfigurationUpdate
	ProcedureRANConfigurationUpdateAcknowledge
	ProcedureRANConfigurationUpdateFailure
	ProcedureAMFConfigurationUpdate
	ProcedureAMFConfigurationUpdateAcknowledge
	ProcedureAMFConfigurationUpdateFailure

	// Transport procedures
	ProcedureUplinkRANStatusTransfer
	ProcedureUplinkRANConfigurationTransfer
	ProcedureUplinkUEAssociatedNRPPaTransport
	ProcedureUplinkNonUEAssociatedNRPPaTransport
	ProcedureDownlinkUEAssociatedNRPPaTransport
	ProcedureDownlinkNonUEAssociatedNRPPaTransport

	// Paging procedures
	ProcedurePaging

	// Overload procedures
	ProcedureOverloadStart
	ProcedureOverloadStop

	// Trace procedures
	ProcedureDeactivateTrace
	ProcedureTraceStart
	ProcedureTraceFailureIndication

	// PWS (Public Warning System) procedures
	ProcedureWriteReplaceWarningRequest
	ProcedureWriteReplaceWarningResponse
	ProcedurePWSFailureIndication
	ProcedurePWSRestartIndication

	// AMF Status procedures
	ProcedureAMFStatusIndication

	// UE TNLA Binding procedures
	ProcedureUETNLABindingReleaseRequest

	// Reroute NAS procedures
	ProcedureRerouteNASRequest

	// Secondary RAT Data Usage procedures
	ProcedureSecondaryRATDataUsageReport

	// Private Message procedures
	ProcedurePrivateMessage

	// Other procedures
	ProcedureNASNonDeliveryIndication
	ProcedureErrorIndication
	ProcedureCellTrafficTrace
)

// NGAPHandler represents the handler interface for NGAP procedures
type NGAPHandler interface {
	// NG Setup procedures (비활성화 - 내부 함수 호출에서는 불필요)
	// HandleNGSetup(ctx context.Context, request *NGSetupRequest) (*NGSetupResponse, error)
	// HandleNGReset(ctx context.Context, request *NGResetRequest) (*NGResetResponse, error)
	// HandleNGResetAcknowledge(ctx context.Context, request *NGResetAcknowledgeRequest) (*NGResetAcknowledgeResponse, error)

	// UE Context procedures
	HandleInitialUEMessage(ctx context.Context, request *InitialUEMessageRequest) (*InitialUEMessageResponse, error)
	HandleDownlinkNASTransport(ctx context.Context, request *DownlinkNASTransportRequest) (*DownlinkNASTransportResponse, error)
	HandleUplinkNASTransport(ctx context.Context, request *UplinkNASTransportRequest) (*UplinkNASTransportResponse, error)
	HandleInitialContextSetup(ctx context.Context, request *InitialContextSetupRequest) (*InitialContextSetupResponse, error)
	HandleInitialContextSetupFailure(ctx context.Context, request *InitialContextSetupFailureRequest) (*InitialContextSetupFailureResponse, error)
	HandleUEContextReleaseRequest(ctx context.Context, request *UEContextReleaseRequest) (*UEContextReleaseResponse, error)
	HandleUEContextReleaseCommand(ctx context.Context, request *UEContextReleaseCommandRequest) (*UEContextReleaseCommandResponse, error)
	HandleUEContextReleaseComplete(ctx context.Context, request *UEContextReleaseCompleteRequest) (*UEContextReleaseCompleteResponse, error)
	HandleUEContextModificationRequest(ctx context.Context, request *UEContextModificationRequest) (*UEContextModificationResponse, error)
	HandleUEContextModificationResponse(ctx context.Context, request *UEContextModificationResponseRequest) (*UEContextModificationResponseResponse, error)
	HandleUEContextModificationFailure(ctx context.Context, request *UEContextModificationFailureRequest) (*UEContextModificationFailureResponse, error)

	// PDU Session procedures
	HandlePDUSessionResourceSetup(ctx context.Context, request *PDUSessionResourceSetupRequest) (*PDUSessionResourceSetupResponse, error)
	HandlePDUSessionResourceRelease(ctx context.Context, request *PDUSessionResourceReleaseRequest) (*PDUSessionResourceReleaseResponse, error)
	HandlePDUSessionResourceModify(ctx context.Context, request *PDUSessionResourceModifyRequest) (*PDUSessionResourceModifyResponse, error)
	HandlePDUSessionResourceModifyIndication(ctx context.Context, request *PDUSessionResourceModifyIndicationRequest) (*PDUSessionResourceModifyIndicationResponse, error)
	HandlePDUSessionResourceNotify(ctx context.Context, request *PDUSessionResourceNotifyRequest) (*PDUSessionResourceNotifyResponse, error)

	// Handover procedures
	HandleHandoverRequired(ctx context.Context, request *HandoverRequiredRequest) (*HandoverRequiredResponse, error)
	HandleHandoverRequest(ctx context.Context, request *HandoverRequest) (*HandoverRequestResponse, error)
	HandleHandoverRequestAcknowledge(ctx context.Context, request *HandoverRequestAcknowledgeRequest) (*HandoverRequestAcknowledgeResponse, error)
	HandleHandoverFailure(ctx context.Context, request *HandoverFailureRequest) (*HandoverFailureResponse, error)
	HandleHandoverNotify(ctx context.Context, request *HandoverNotifyRequest) (*HandoverNotifyResponse, error)
	HandleHandoverCancel(ctx context.Context, request *HandoverCancelRequest) (*HandoverCancelResponse, error)
	HandleHandoverCancelAcknowledge(ctx context.Context, request *HandoverCancelAcknowledgeRequest) (*HandoverCancelAcknowledgeResponse, error)

	// Path Switch procedures
	HandlePathSwitchRequest(ctx context.Context, request *PathSwitchRequest) (*PathSwitchResponse, error)
	HandlePathSwitchRequestAcknowledge(ctx context.Context, request *PathSwitchRequestAcknowledgeRequest) (*PathSwitchRequestAcknowledgeResponse, error)
	HandlePathSwitchRequestFailure(ctx context.Context, request *PathSwitchRequestFailureRequest) (*PathSwitchRequestFailureResponse, error)

	// RRC procedures
	HandleUERadioCapabilityCheckRequest(ctx context.Context, request *UERadioCapabilityCheckRequest) (*UERadioCapabilityCheckResponse, error)
	HandleUERadioCapabilityCheckResponse(ctx context.Context, request *UERadioCapabilityCheckResponseRequest) (*UERadioCapabilityCheckResponseResponse, error)
	HandleUERadioCapabilityInfoIndication(ctx context.Context, request *UERadioCapabilityInfoIndicationRequest) (*UERadioCapabilityInfoIndicationResponse, error)
	HandleRRCInactiveTransitionReport(ctx context.Context, request *RRCInactiveTransitionReportRequest) (*RRCInactiveTransitionReportResponse, error)

	// Location procedures
	HandleLocationReport(ctx context.Context, request *LocationReportRequest) (*LocationReportResponse, error)
	HandleLocationReportingFailureIndication(ctx context.Context, request *LocationReportingFailureIndicationRequest) (*LocationReportingFailureIndicationResponse, error)

	// Configuration procedures
	HandleRANConfigurationUpdate(ctx context.Context, request *RANConfigurationUpdateRequest) (*RANConfigurationUpdateResponse, error)
	HandleRANConfigurationUpdateAcknowledge(ctx context.Context, request *RANConfigurationUpdateAcknowledgeRequest) (*RANConfigurationUpdateAcknowledgeResponse, error)
	HandleRANConfigurationUpdateFailure(ctx context.Context, request *RANConfigurationUpdateFailureRequest) (*RANConfigurationUpdateFailureResponse, error)
	HandleAMFConfigurationUpdate(ctx context.Context, request *AMFConfigurationUpdateRequest) (*AMFConfigurationUpdateResponse, error)
	HandleAMFConfigurationUpdateAcknowledge(ctx context.Context, request *AMFConfigurationUpdateAcknowledgeRequest) (*AMFConfigurationUpdateAcknowledgeResponse, error)
	HandleAMFConfigurationUpdateFailure(ctx context.Context, request *AMFConfigurationUpdateFailureRequest) (*AMFConfigurationUpdateFailureResponse, error)

	// Transport procedures
	HandleUplinkRANStatusTransfer(ctx context.Context, request *UplinkRANStatusTransferRequest) (*UplinkRANStatusTransferResponse, error)
	HandleUplinkRANConfigurationTransfer(ctx context.Context, request *UplinkRANConfigurationTransferRequest) (*UplinkRANConfigurationTransferResponse, error)
	HandleUplinkUEAssociatedNRPPaTransport(ctx context.Context, request *UplinkUEAssociatedNRPPaTransportRequest) (*UplinkUEAssociatedNRPPaTransportResponse, error)
	HandleUplinkNonUEAssociatedNRPPaTransport(ctx context.Context, request *UplinkNonUEAssociatedNRPPaTransportRequest) (*UplinkNonUEAssociatedNRPPaTransportResponse, error)
	HandleDownlinkUEAssociatedNRPPaTransport(ctx context.Context, request *DownlinkUEAssociatedNRPPaTransportRequest) (*DownlinkUEAssociatedNRPPaTransportResponse, error)
	HandleDownlinkNonUEAssociatedNRPPaTransport(ctx context.Context, request *DownlinkNonUEAssociatedNRPPaTransportRequest) (*DownlinkNonUEAssociatedNRPPaTransportResponse, error)

	// Paging procedures
	HandlePaging(ctx context.Context, request *PagingRequest) (*PagingResponse, error)

	// Overload procedures
	HandleOverloadStart(ctx context.Context, request *OverloadStartRequest) (*OverloadStartResponse, error)
	HandleOverloadStop(ctx context.Context, request *OverloadStopRequest) (*OverloadStopResponse, error)

	// Trace procedures
	HandleDeactivateTrace(ctx context.Context, request *DeactivateTraceRequest) (*DeactivateTraceResponse, error)
	HandleTraceStart(ctx context.Context, request *TraceStartRequest) (*TraceStartResponse, error)
	HandleTraceFailureIndication(ctx context.Context, request *TraceFailureIndicationRequest) (*TraceFailureIndicationResponse, error)

	// PWS (Public Warning System) procedures
	HandleWriteReplaceWarningRequest(ctx context.Context, request *WriteReplaceWarningRequest) (*WriteReplaceWarningResponse, error)
	HandlePWSFailureIndication(ctx context.Context, request *PWSFailureIndicationRequest) (*PWSFailureIndicationResponse, error)
	HandlePWSRestartIndication(ctx context.Context, request *PWSRestartIndicationRequest) (*PWSRestartIndicationResponse, error)

	// AMF Status procedures
	HandleAMFStatusIndication(ctx context.Context, request *AMFStatusIndicationRequest) (*AMFStatusIndicationResponse, error)

	// UE TNLA Binding procedures
	HandleUETNLABindingReleaseRequest(ctx context.Context, request *UETNLABindingReleaseRequest) (*UETNLABindingReleaseResponse, error)

	// Reroute NAS procedures
	HandleRerouteNASRequest(ctx context.Context, request *RerouteNASRequest) (*RerouteNASResponse, error)

	// Secondary RAT Data Usage procedures
	HandleSecondaryRATDataUsageReport(ctx context.Context, request *SecondaryRATDataUsageReportRequest) (*SecondaryRATDataUsageReportResponse, error)

	// Private Message procedures
	HandlePrivateMessage(ctx context.Context, request *PrivateMessageRequest) (*PrivateMessageResponse, error)

	// Other procedures
	HandleNASNonDeliveryIndication(ctx context.Context, request *NASNonDeliveryIndicationRequest) (*NASNonDeliveryIndicationResponse, error)
	HandleErrorIndication(ctx context.Context, request *ErrorIndicationRequest) (*ErrorIndicationResponse, error)
	HandleCellTrafficTrace(ctx context.Context, request *CellTrafficTraceRequest) (*CellTrafficTraceResponse, error)
}

// Common request/response structures
// NG Setup procedures (비활성화 - 내부 함수 호출에서는 불필요)
/*
type NGSetupRequest struct {
	GlobalRANNodeID  *ngapType.GlobalRANNodeID
	RANNodeName      *ngapType.RANNodeName
	SupportedTAList  *ngapType.SupportedTAList
	DefaultPagingDRX *ngapType.PagingDRX
}

type NGSetupResponse struct {
	AMFName                *ngapType.AMFName
	ServedGUAMIList        *ngapType.ServedGUAMIList
	RelativeAMFCapacity    *ngapType.RelativeAMFCapacity
	PLMNSupportList        *ngapType.PLMNSupportList
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type NGSetupFailure struct {
	Cause                  *ngapType.Cause
	TimeToWait             *ngapType.TimeToWait
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type NGResetRequest struct {
	Cause *ngapType.Cause
}

type NGResetResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type NGResetAcknowledgeRequest struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type NGResetAcknowledgeResponse struct {
	// Empty response
}
*/

type InitialUEMessageRequest struct {
	RANUENGAPID             *ngapType.RANUENGAPID
	NASPDU                  *ngapType.NASPDU
	UserLocationInformation *ngapType.UserLocationInformation
	RRCEstablishmentCause   *ngapType.RRCEstablishmentCause
	UEContextRequest        *ngapType.UEContextRequest
	AllowedNSSAI            *ngapType.AllowedNSSAI
}

type InitialUEMessageResponse struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANPagingPriority      *ngapType.RANPagingPriority
	NASPDU                 *ngapType.NASPDU
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type DownlinkNASTransportRequest struct {
	AMFUENGAPID               *ngapType.AMFUENGAPID
	RANUENGAPID               *ngapType.RANUENGAPID
	NASPDU                    *ngapType.NASPDU
	MobilityRestrictionList   *ngapType.MobilityRestrictionList
	IndexToRFSP               *ngapType.IndexToRFSP
	UEAggregateMaximumBitRate *ngapType.UEAggregateMaximumBitRate
	AllowedNSSAI              *ngapType.AllowedNSSAI
	UESecurityCapabilities    *ngapType.UESecurityCapabilities
	SecurityKey               *ngapType.SecurityKey
	TraceActivation           *ngapType.TraceActivation
}

type DownlinkNASTransportResponse struct {
	RANPagingPriority      *ngapType.RANPagingPriority
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type UplinkNASTransportRequest struct {
	AMFUENGAPID             *ngapType.AMFUENGAPID
	RANUENGAPID             *ngapType.RANUENGAPID
	NASPDU                  *ngapType.NASPDU
	UserLocationInformation *ngapType.UserLocationInformation
}

type UplinkNASTransportResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type InitialContextSetupRequest struct {
	AMFUENGAPID                        *ngapType.AMFUENGAPID
	RANUENGAPID                        *ngapType.RANUENGAPID
	OldAMF                             *ngapType.AMFName
	UEAggregateMaximumBitRate          *ngapType.UEAggregateMaximumBitRate
	CoreNetworkAssistanceInformation   *ngapType.CoreNetworkAssistanceInformation
	GUAMI                              *ngapType.GUAMI
	PDUSessionResourceSetupListCxtReq  *ngapType.PDUSessionResourceSetupListCxtReq
	AllowedNSSAI                       *ngapType.AllowedNSSAI
	UESecurityCapabilities             *ngapType.UESecurityCapabilities
	SecurityKey                        *ngapType.SecurityKey
	TraceActivation                    *ngapType.TraceActivation
	MobilityRestrictionList            *ngapType.MobilityRestrictionList
	MaskedIMEISV                       *ngapType.MaskedIMEISV
	NASPDU                             *ngapType.NASPDU
	EmergencyFallbackIndicator         *ngapType.EmergencyFallbackIndicator
	RRCInactiveTransitionReportRequest *ngapType.RRCInactiveTransitionReportRequest
	UERadioCapabilityForPaging         *ngapType.UERadioCapabilityForPaging
	RedirectionVoiceFallback           *ngapType.RedirectionVoiceFallback
	LocationReportingRequestType       *ngapType.LocationReportingRequestType
	CNTypeRestrictionsForEquivalent    *ngapType.CNTypeRestrictionsForEquivalent
	CNTypeRestrictionsForServing       *ngapType.CNTypeRestrictionsForServing
	GlobalRANNodeID                    *ngapType.GlobalRANNodeID
	TypeOfError                        *ngapType.TypeOfError
	CriticalityDiagnostics             *ngapType.CriticalityDiagnostics
	DirectForwardingPathAvailability   *ngapType.DirectForwardingPathAvailability
}

type InitialContextSetupResponse struct {
	AMFUENGAPID                               *ngapType.AMFUENGAPID
	RANUENGAPID                               *ngapType.RANUENGAPID
	PDUSessionResourceSetupListCxtRes         *ngapType.PDUSessionResourceSetupListCxtRes
	PDUSessionResourceFailedToSetupListCxtRes *ngapType.PDUSessionResourceFailedToSetupListCxtRes
	CriticalityDiagnostics                    *ngapType.CriticalityDiagnostics
}

type InitialContextSetupFailureRequest struct {
	AMFUENGAPID                                *ngapType.AMFUENGAPID
	RANUENGAPID                                *ngapType.RANUENGAPID
	PDUSessionResourceFailedToSetupListCxtFail *ngapType.PDUSessionResourceFailedToSetupListCxtFail
	Cause                                      *ngapType.Cause
	CriticalityDiagnostics                     *ngapType.CriticalityDiagnostics
}

type InitialContextSetupFailureResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type UEContextReleaseRequest struct {
	AMFUENGAPID                     *ngapType.AMFUENGAPID
	RANUENGAPID                     *ngapType.RANUENGAPID
	PDUSessionResourceListCxtRelReq *ngapType.PDUSessionResourceListCxtRelReq
	AllocationAndRetentionPriority  *ngapType.AllocationAndRetentionPriority
	SourceAMFUENGAPID               *ngapType.AMFUENGAPID
	TargetAMFUENGAPID               *ngapType.AMFUENGAPID
	CriticalityDiagnostics          *ngapType.CriticalityDiagnostics
}

type UEContextReleaseResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type UEContextReleaseCommandRequest struct {
	AMFUENGAPID                     *ngapType.AMFUENGAPID
	RANUENGAPID                     *ngapType.RANUENGAPID
	PDUSessionResourceListCxtRelCmd *ngapType.PDUSessionResourceListCxtRelCmd
	AllocationAndRetentionPriority  *ngapType.AllocationAndRetentionPriority
	TargetAMFUENGAPID               *ngapType.AMFUENGAPID
	CriticalityDiagnostics          *ngapType.CriticalityDiagnostics
}

type UEContextReleaseCommandResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type UEContextReleaseCompleteRequest struct {
	AMFUENGAPID                     *ngapType.AMFUENGAPID
	RANUENGAPID                     *ngapType.RANUENGAPID
	PDUSessionResourceListCxtRelCpl *ngapType.PDUSessionResourceListCxtRelCpl
	UserLocationInformation         *ngapType.UserLocationInformation
	CriticalityDiagnostics          *ngapType.CriticalityDiagnostics
}

type UEContextReleaseCompleteResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type UEContextModificationRequest struct {
	AMFUENGAPID                        *ngapType.AMFUENGAPID
	RANUENGAPID                        *ngapType.RANUENGAPID
	RANPagingPriority                  *ngapType.RANPagingPriority
	SecurityKey                        *ngapType.SecurityKey
	IndexToRFSP                        *ngapType.IndexToRFSP
	MobilityRestrictionList            *ngapType.MobilityRestrictionList
	UEAggregateMaximumBitRate          *ngapType.UEAggregateMaximumBitRate
	AllowedNSSAI                       *ngapType.AllowedNSSAI
	NASPDU                             *ngapType.NASPDU
	CoreNetworkAssistanceInformation   *ngapType.CoreNetworkAssistanceInformation
	EmergencyFallbackIndicator         *ngapType.EmergencyFallbackIndicator
	RRCInactiveTransitionReportRequest *ngapType.RRCInactiveTransitionReportRequest
	UERadioCapabilityForPaging         *ngapType.UERadioCapabilityForPaging
	RedirectionVoiceFallback           *ngapType.RedirectionVoiceFallback
	LocationReportingRequestType       *ngapType.LocationReportingRequestType
	CriticalityDiagnostics             *ngapType.CriticalityDiagnostics
}

type UEContextModificationResponse struct {
	AMFUENGAPID                         *ngapType.AMFUENGAPID
	RANUENGAPID                         *ngapType.RANUENGAPID
	RRCInactiveTransitionReportResponse *ngapType.RRCInactiveTransitionReportResponse
	CriticalityDiagnostics              *ngapType.CriticalityDiagnostics
}

type UEContextModificationResponseRequest struct {
	AMFUENGAPID                         *ngapType.AMFUENGAPID
	RANUENGAPID                         *ngapType.RANUENGAPID
	RRCInactiveTransitionReportResponse *ngapType.RRCInactiveTransitionReportResponse
	CriticalityDiagnostics              *ngapType.CriticalityDiagnostics
}

type UEContextModificationResponseResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type UEContextModificationFailureRequest struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANUENGAPID            *ngapType.RANUENGAPID
	Cause                  *ngapType.Cause
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type UEContextModificationFailureResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type PDUSessionResourceSetupRequest struct {
	AMFUENGAPID                              *ngapType.AMFUENGAPID
	RANUENGAPID                              *ngapType.RANUENGAPID
	PDUSessionResourceSetupListSUReq         *ngapType.PDUSessionResourceSetupListSUReq
	PDUSessionResourceToBeSwitchedDLList     *ngapType.PDUSessionResourceToBeSwitchedDLList
	PDUSessionResourceSwitchedList           *ngapType.PDUSessionResourceSwitchedList
	PDUSessionResourceFailedToSetupListSURes *ngapType.PDUSessionResourceFailedToSetupListSURes
	CriticalityDiagnostics                   *ngapType.CriticalityDiagnostics
}

type PDUSessionResourceSetupResponse struct {
	AMFUENGAPID                              *ngapType.AMFUENGAPID
	RANUENGAPID                              *ngapType.RANUENGAPID
	PDUSessionResourceSetupListSURes         *ngapType.PDUSessionResourceSetupListSURes
	PDUSessionResourceFailedToSetupListSURes *ngapType.PDUSessionResourceFailedToSetupListSURes
	CriticalityDiagnostics                   *ngapType.CriticalityDiagnostics
}

type PDUSessionResourceReleaseRequest struct {
	AMFUENGAPID                              *ngapType.AMFUENGAPID
	RANUENGAPID                              *ngapType.RANUENGAPID
	PDUSessionResourceToBeReleasedListRelCmd *ngapType.PDUSessionResourceToBeReleasedListRelCmd
	CriticalityDiagnostics                   *ngapType.CriticalityDiagnostics
}

type PDUSessionResourceReleaseResponse struct {
	AMFUENGAPID                          *ngapType.AMFUENGAPID
	RANUENGAPID                          *ngapType.RANUENGAPID
	PDUSessionResourceReleasedListRelRes *ngapType.PDUSessionResourceReleasedListRelRes
	CriticalityDiagnostics               *ngapType.CriticalityDiagnostics
}

type PDUSessionResourceModifyRequest struct {
	AMFUENGAPID                                *ngapType.AMFUENGAPID
	RANUENGAPID                                *ngapType.RANUENGAPID
	PDUSessionResourceModifyListModReq         *ngapType.PDUSessionResourceModifyListModReq
	PDUSessionResourceToBeSwitchedDLList       *ngapType.PDUSessionResourceToBeSwitchedDLList
	PDUSessionResourceSwitchedList             *ngapType.PDUSessionResourceSwitchedList
	PDUSessionResourceFailedToModifyListModRes *ngapType.PDUSessionResourceFailedToModifyListModRes
	CriticalityDiagnostics                     *ngapType.CriticalityDiagnostics
}

type PDUSessionResourceModifyResponse struct {
	AMFUENGAPID                                *ngapType.AMFUENGAPID
	RANUENGAPID                                *ngapType.RANUENGAPID
	PDUSessionResourceModifyListModRes         *ngapType.PDUSessionResourceModifyListModRes
	PDUSessionResourceFailedToModifyListModRes *ngapType.PDUSessionResourceFailedToModifyListModRes
	CriticalityDiagnostics                     *ngapType.CriticalityDiagnostics
}

type PDUSessionResourceModifyIndicationRequest struct {
	AMFUENGAPID                                *ngapType.AMFUENGAPID
	RANUENGAPID                                *ngapType.RANUENGAPID
	PDUSessionResourceModifyListModInd         *ngapType.PDUSessionResourceModifyListModInd
	PDUSessionResourceToBeSwitchedDLList       *ngapType.PDUSessionResourceToBeSwitchedDLList
	PDUSessionResourceSwitchedList             *ngapType.PDUSessionResourceSwitchedList
	PDUSessionResourceFailedToModifyListModRes *ngapType.PDUSessionResourceFailedToModifyListModRes
	CriticalityDiagnostics                     *ngapType.CriticalityDiagnostics
}

type PDUSessionResourceModifyIndicationResponse struct {
	AMFUENGAPID                                *ngapType.AMFUENGAPID
	RANUENGAPID                                *ngapType.RANUENGAPID
	PDUSessionResourceModifyListModRes         *ngapType.PDUSessionResourceModifyListModRes
	PDUSessionResourceFailedToModifyListModRes *ngapType.PDUSessionResourceFailedToModifyListModRes
	CriticalityDiagnostics                     *ngapType.CriticalityDiagnostics
}

type PDUSessionResourceNotifyRequest struct {
	AMFUENGAPID                       *ngapType.AMFUENGAPID
	RANUENGAPID                       *ngapType.RANUENGAPID
	PDUSessionResourceNotifyList      *ngapType.PDUSessionResourceNotifyList
	PDUSessionResourceReleasedListNot *ngapType.PDUSessionResourceReleasedListNot
	UserLocationInformation           *ngapType.UserLocationInformation
	CriticalityDiagnostics            *ngapType.CriticalityDiagnostics
}

type PDUSessionResourceNotifyResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

// Handover procedures
type HandoverRequiredRequest struct {
	AMFUENGAPID                        *ngapType.AMFUENGAPID
	RANUENGAPID                        *ngapType.RANUENGAPID
	DirectForwardingPathAvailability   *ngapType.DirectForwardingPathAvailability
	HandoverType                       *ngapType.HandoverType
	Cause                              *ngapType.Cause
	TargetID                           *ngapType.TargetID
	PDUSessionResourceListHORqd        *ngapType.PDUSessionResourceListHORqd
	SourceToTargetTransparentContainer *ngapType.SourceToTargetTransparentContainer
	CriticalityDiagnostics             *ngapType.CriticalityDiagnostics
}

type HandoverRequiredResponse struct {
	AMFUENGAPID                              *ngapType.AMFUENGAPID
	RANUENGAPID                              *ngapType.RANUENGAPID
	PDUSessionResourceListHORqd              *ngapType.PDUSessionResourceListHORqd
	PDUSessionResourceFailedToSetupListHORqd *ngapType.PDUSessionResourceFailedToSetupListHORqd
	TargetToSourceTransparentContainer       *ngapType.TargetToSourceTransparentContainer
	CriticalityDiagnostics                   *ngapType.CriticalityDiagnostics
}

type HandoverRequest struct {
	AMFUENGAPID                        *ngapType.AMFUENGAPID
	RANUENGAPID                        *ngapType.RANUENGAPID
	HandoverType                       *ngapType.HandoverType
	Cause                              *ngapType.Cause
	UEAggregateMaximumBitRate          *ngapType.UEAggregateMaximumBitRate
	CoreNetworkAssistanceInformation   *ngapType.CoreNetworkAssistanceInformation
	PDUSessionResourceSetupListHOReq   *ngapType.PDUSessionResourceSetupListHOReq
	AllowedNSSAI                       *ngapType.AllowedNSSAI
	TraceActivation                    *ngapType.TraceActivation
	MaskedIMEISV                       *ngapType.MaskedIMEISV
	SourceToTargetTransparentContainer *ngapType.SourceToTargetTransparentContainer
	MobilityRestrictionList            *ngapType.MobilityRestrictionList
	LocationReportingRequestType       *ngapType.LocationReportingRequestType
	RRCInactiveTransitionReportRequest *ngapType.RRCInactiveTransitionReportRequest
	GUAMI                              *ngapType.GUAMI
	RedirectionVoiceFallback           *ngapType.RedirectionVoiceFallback
	CNTypeRestrictionsForEquivalent    *ngapType.CNTypeRestrictionsForEquivalent
	CNTypeRestrictionsForServing       *ngapType.CNTypeRestrictionsForServing
	CriticalityDiagnostics             *ngapType.CriticalityDiagnostics
}

type HandoverRequestResponse struct {
	AMFUENGAPID                              *ngapType.AMFUENGAPID
	RANUENGAPID                              *ngapType.RANUENGAPID
	PDUSessionResourceSetupListHORsp         *ngapType.PDUSessionResourceSetupListHORsp
	PDUSessionResourceFailedToSetupListHORsp *ngapType.PDUSessionResourceFailedToSetupListHORsp
	TargetToSourceTransparentContainer       *ngapType.TargetToSourceTransparentContainer
	CriticalityDiagnostics                   *ngapType.CriticalityDiagnostics
}

type HandoverRequestAcknowledgeRequest struct {
	AMFUENGAPID                              *ngapType.AMFUENGAPID
	RANUENGAPID                              *ngapType.RANUENGAPID
	PDUSessionResourceAdmittedList           *ngapType.PDUSessionResourceAdmittedList
	PDUSessionResourceFailedToSetupListHOAck *ngapType.PDUSessionResourceFailedToSetupListHOAck
	TargetToSourceTransparentContainer       *ngapType.TargetToSourceTransparentContainer
	CriticalityDiagnostics                   *ngapType.CriticalityDiagnostics
}

type HandoverRequestAcknowledgeResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type HandoverFailureRequest struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANUENGAPID            *ngapType.RANUENGAPID
	Cause                  *ngapType.Cause
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type HandoverFailureResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type HandoverNotifyRequest struct {
	AMFUENGAPID                    *ngapType.AMFUENGAPID
	RANUENGAPID                    *ngapType.RANUENGAPID
	UserLocationInformation        *ngapType.UserLocationInformation
	PDUSessionResourceListHONotify *ngapType.PDUSessionResourceListHONotify
	CriticalityDiagnostics         *ngapType.CriticalityDiagnostics
}

type HandoverNotifyResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type HandoverCancelRequest struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANUENGAPID            *ngapType.RANUENGAPID
	Cause                  *ngapType.Cause
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type HandoverCancelResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type HandoverCancelAcknowledgeRequest struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANUENGAPID            *ngapType.RANUENGAPID
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type HandoverCancelAcknowledgeResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

// Path Switch procedures
type PathSwitchRequest struct {
	AMFUENGAPID                              *ngapType.AMFUENGAPID
	RANUENGAPID                              *ngapType.RANUENGAPID
	UserLocationInformation                  *ngapType.UserLocationInformation
	PDUSessionResourceToBeSwitchedDLList     *ngapType.PDUSessionResourceToBeSwitchedDLList
	PDUSessionResourceSwitchedList           *ngapType.PDUSessionResourceSwitchedList
	PDUSessionResourceFailedToSetupListPSReq *ngapType.PDUSessionResourceFailedToSetupListPSReq
	SourceToTargetTransparentContainer       *ngapType.SourceToTargetTransparentContainer
	CriticalityDiagnostics                   *ngapType.CriticalityDiagnostics
}

type PathSwitchResponse struct {
	AMFUENGAPID                              *ngapType.AMFUENGAPID
	RANUENGAPID                              *ngapType.RANUENGAPID
	PDUSessionResourceSwitchedList           *ngapType.PDUSessionResourceSwitchedList
	PDUSessionResourceFailedToSetupListPSAck *ngapType.PDUSessionResourceFailedToSetupListPSAck
	TargetToSourceTransparentContainer       *ngapType.TargetToSourceTransparentContainer
	CriticalityDiagnostics                   *ngapType.CriticalityDiagnostics
}

type PathSwitchRequestAcknowledgeRequest struct {
	AMFUENGAPID                              *ngapType.AMFUENGAPID
	RANUENGAPID                              *ngapType.RANUENGAPID
	PDUSessionResourceSwitchedList           *ngapType.PDUSessionResourceSwitchedList
	PDUSessionResourceFailedToSetupListPSAck *ngapType.PDUSessionResourceFailedToSetupListPSAck
	TargetToSourceTransparentContainer       *ngapType.TargetToSourceTransparentContainer
	CriticalityDiagnostics                   *ngapType.CriticalityDiagnostics
}

type PathSwitchRequestAcknowledgeResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type PathSwitchRequestFailureRequest struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANUENGAPID            *ngapType.RANUENGAPID
	Cause                  *ngapType.Cause
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type PathSwitchRequestFailureResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

// RRC procedures
type UERadioCapabilityCheckRequest struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANUENGAPID            *ngapType.RANUENGAPID
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type UERadioCapabilityCheckResponse struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANUENGAPID            *ngapType.RANUENGAPID
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type UERadioCapabilityCheckResponseRequest struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANUENGAPID            *ngapType.RANUENGAPID
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type UERadioCapabilityCheckResponseResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type UERadioCapabilityInfoIndicationRequest struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANUENGAPID            *ngapType.RANUENGAPID
	UERadioCapability      *ngapType.UERadioCapability
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type UERadioCapabilityInfoIndicationResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type RRCInactiveTransitionReportRequest struct {
	AMFUENGAPID             *ngapType.AMFUENGAPID
	RANUENGAPID             *ngapType.RANUENGAPID
	RRCState                *ngapType.RRCState
	UserLocationInformation *ngapType.UserLocationInformation
	CriticalityDiagnostics  *ngapType.CriticalityDiagnostics
}

type RRCInactiveTransitionReportResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

// Location procedures
type LocationReportRequest struct {
	AMFUENGAPID             *ngapType.AMFUENGAPID
	RANUENGAPID             *ngapType.RANUENGAPID
	UserLocationInformation *ngapType.UserLocationInformation
	CriticalityDiagnostics  *ngapType.CriticalityDiagnostics
}

type LocationReportResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type LocationReportingFailureIndicationRequest struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANUENGAPID            *ngapType.RANUENGAPID
	Cause                  *ngapType.Cause
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type LocationReportingFailureIndicationResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

// Configuration procedures
type RANConfigurationUpdateRequest struct {
	GlobalRANNodeID        *ngapType.GlobalRANNodeID
	RANNodeName            *ngapType.RANNodeName
	SupportedTAList        *ngapType.SupportedTAList
	DefaultPagingDRX       *ngapType.PagingDRX
	GlobalRANNodeIDList    *ngapType.GlobalRANNodeIDList
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type RANConfigurationUpdateResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type RANConfigurationUpdateAcknowledgeRequest struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type RANConfigurationUpdateAcknowledgeResponse struct {
	// Empty response
}

type RANConfigurationUpdateFailureRequest struct {
	Cause                  *ngapType.Cause
	TimeToWait             *ngapType.TimeToWait
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type RANConfigurationUpdateFailureResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type AMFConfigurationUpdateRequest struct {
	AMFName                       *ngapType.AMFName
	ServedGUAMIList               *ngapType.ServedGUAMIList
	RelativeAMFCapacity           *ngapType.RelativeAMFCapacity
	PLMNSupportList               *ngapType.PLMNSupportList
	AMFTNLAssociationToAddList    *ngapType.AMFTNLAssociationToAddList
	AMFTNLAssociationToRemoveList *ngapType.AMFTNLAssociationToRemoveList
	AMFTNLAssociationToUpdateList *ngapType.AMFTNLAssociationToUpdateList
	CriticalityDiagnostics        *ngapType.CriticalityDiagnostics
}

type AMFConfigurationUpdateResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type AMFConfigurationUpdateAcknowledgeRequest struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type AMFConfigurationUpdateAcknowledgeResponse struct {
	// Empty response
}

type AMFConfigurationUpdateFailureRequest struct {
	Cause                  *ngapType.Cause
	TimeToWait             *ngapType.TimeToWait
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type AMFConfigurationUpdateFailureResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

// Transport procedures
type UplinkRANStatusTransferRequest struct {
	AMFUENGAPID                           *ngapType.AMFUENGAPID
	RANUENGAPID                           *ngapType.RANUENGAPID
	RANStatusTransferTransparentContainer *ngapType.RANStatusTransferTransparentContainer
	CriticalityDiagnostics                *ngapType.CriticalityDiagnostics
}

type UplinkRANStatusTransferResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type UplinkRANConfigurationTransferRequest struct {
	RANConfigurationTransferTransparentContainer *ngapType.RANConfigurationTransferTransparentContainer
	CriticalityDiagnostics                       *ngapType.CriticalityDiagnostics
}

type UplinkRANConfigurationTransferResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type UplinkUEAssociatedNRPPaTransportRequest struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANUENGAPID            *ngapType.RANUENGAPID
	RoutingID              *ngapType.RoutingID
	NRPPaPDU               *ngapType.NRPPaPDU
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type UplinkUEAssociatedNRPPaTransportResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type UplinkNonUEAssociatedNRPPaTransportRequest struct {
	RoutingID              *ngapType.RoutingID
	NRPPaPDU               *ngapType.NRPPaPDU
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type UplinkNonUEAssociatedNRPPaTransportResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type DownlinkUEAssociatedNRPPaTransportRequest struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANUENGAPID            *ngapType.RANUENGAPID
	RoutingID              *ngapType.RoutingID
	NRPPaPDU               *ngapType.NRPPaPDU
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type DownlinkUEAssociatedNRPPaTransportResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type DownlinkNonUEAssociatedNRPPaTransportRequest struct {
	RoutingID              *ngapType.RoutingID
	NRPPaPDU               *ngapType.NRPPaPDU
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type DownlinkNonUEAssociatedNRPPaTransportResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

// Other procedures
type NASNonDeliveryIndicationRequest struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANUENGAPID            *ngapType.RANUENGAPID
	Cause                  *ngapType.Cause
	NASPDU                 *ngapType.NASPDU
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type NASNonDeliveryIndicationResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type ErrorIndicationRequest struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANUENGAPID            *ngapType.RANUENGAPID
	Cause                  *ngapType.Cause
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type ErrorIndicationResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type CellTrafficTraceRequest struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANUENGAPID            *ngapType.RANUENGAPID
	TraceActivation        *ngapType.TraceActivation
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type CellTrafficTraceResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

// Error types
type NGAPError struct {
	Code    int
	Message string
}

func (e *NGAPError) Error() string {
	return fmt.Sprintf("NGAP Error %d: %s", e.Code, e.Message)
}

// Common error codes
const (
	ErrorCodeInvalidRequest   = 1001
	ErrorCodeTimeout          = 1002
	ErrorCodeConnectionFailed = 1003
	ErrorCodeInternalError    = 1004
)

// Paging procedures
type PagingRequest struct {
	UEPagingIdentity           *ngapType.UEPagingIdentity
	PagingDRX                  *ngapType.PagingDRX
	TAIListForPaging           *ngapType.TAIListForPaging
	PagingPriority             *ngapType.PagingPriority
	UERadioCapabilityForPaging *ngapType.UERadioCapabilityForPaging
	PagingOriginNon3GPP        *ngapType.PagingOriginNon3GPP
	PagingAttemptInformation   *ngapType.PagingAttemptInformation
	CriticalityDiagnostics     *ngapType.CriticalityDiagnostics
}

type PagingResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

// Overload procedures
type OverloadStartRequest struct {
	AMFOverloadResponse               *ngapType.OverloadResponse
	AMFTrafficLoadReductionIndication *ngapType.OverloadStartNSSAIList
	OverloadStartNSSAIList            *ngapType.OverloadStartNSSAIList
	CriticalityDiagnostics            *ngapType.CriticalityDiagnostics
}

type OverloadStartResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type OverloadStopRequest struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type OverloadStopResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

// Trace procedures
type DeactivateTraceRequest struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANUENGAPID            *ngapType.RANUENGAPID
	NGRANTraceID           *ngapType.NGRANTraceID
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type DeactivateTraceResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type TraceStartRequest struct {
	AMFUENGAPID                    *ngapType.AMFUENGAPID
	RANUENGAPID                    *ngapType.RANUENGAPID
	NGRANTraceID                   *ngapType.NGRANTraceID
	TraceCollectionEntityIPAddress *ngapType.TransportLayerAddress
	CriticalityDiagnostics         *ngapType.CriticalityDiagnostics
}

type TraceStartResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type TraceFailureIndicationRequest struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANUENGAPID            *ngapType.RANUENGAPID
	NGRANTraceID           *ngapType.NGRANTraceID
	FailureToReport        *ngapType.FailureToReport
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type TraceFailureIndicationResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

// PWS (Public Warning System) procedures
type WriteReplaceWarningRequest struct {
	MessageIdentifier           *ngapType.MessageIdentifier
	SerialNumber                *ngapType.SerialNumber
	WarningAreaList             *ngapType.WarningAreaList
	RepetitionPeriod            *ngapType.RepetitionPeriod
	NumberofBroadcastRequest    *ngapType.NumberofBroadcastRequest
	WarningType                 *ngapType.WarningType
	WarningSecurityInfo         *ngapType.WarningSecurityInfo
	DataCodingScheme            *ngapType.DataCodingScheme
	WarningMessageContents      *ngapType.WarningMessageContents
	ConcurrentWarningMessageInd *ngapType.ConcurrentWarningMessageInd
	CriticalityDiagnostics      *ngapType.CriticalityDiagnostics
}

type WriteReplaceWarningResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type PWSFailureIndicationRequest struct {
	PWSFailureInfoList     *ngapType.PWSFailureInfoList
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type PWSFailureIndicationResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type PWSRestartIndicationRequest struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type PWSRestartIndicationResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

// AMF Status procedures
type AMFStatusIndicationRequest struct {
	UnavailableGUAMIList   *ngapType.UnavailableGUAMIList
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type AMFStatusIndicationResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

// UE TNLA Binding procedures
type UETNLABindingReleaseRequest struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANUENGAPID            *ngapType.RANUENGAPID
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type UETNLABindingReleaseResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

// Reroute NAS procedures
type RerouteNASRequest struct {
	AMFUENGAPID            *ngapType.AMFUENGAPID
	RANUENGAPID            *ngapType.RANUENGAPID
	NGAPMessage            *ngapType.NGAPMessage
	AllowedNSSAI           *ngapType.AllowedNSSAI
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type RerouteNASResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

// Secondary RAT Data Usage procedures
type SecondaryRATDataUsageReportRequest struct {
	AMFUENGAPID                     *ngapType.AMFUENGAPID
	RANUENGAPID                     *ngapType.RANUENGAPID
	SecondaryRATDataUsageReportList *ngapType.SecondaryRATDataUsageReportList
	CriticalityDiagnostics          *ngapType.CriticalityDiagnostics
}

type SecondaryRATDataUsageReportResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

// Private Message procedures
type PrivateMessageRequest struct {
	PrivateIE              *ngapType.PrivateIE
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}

type PrivateMessageResponse struct {
	CriticalityDiagnostics *ngapType.CriticalityDiagnostics
}
