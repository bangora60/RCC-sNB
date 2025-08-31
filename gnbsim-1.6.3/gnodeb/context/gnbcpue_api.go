// SPDX-FileCopyrightText: 2021 Open Networking Foundation <info@opennetworking.org>
//
// SPDX-License-Identifier: Apache-2.0

package context

import (
	"context"
	"fmt"
	"sync"

	"github.com/omec-project/gnbsim/common"
	"github.com/omec-project/gnbsim/logger"
	"github.com/omec-project/gnbsim/ngap_api"
	"github.com/omec-project/ngap/ngapType"
	"go.uber.org/zap"
)

// GnbCpUeAPI는 NGAP API를 사용하는 gNB CP UE 구조체입니다.
type GnbCpUeAPI struct {
	Supi string
	Amf  *GnbAmf
	Gnb  *GNodeB
	Log  *zap.SugaredLogger

	// GnbCpUe writes messages to UE on this channel
	WriteUeChan chan common.InterfaceMessage

	// GnbCpUe reads messages from all other workers and UE on this channel
	ReadChan chan common.InterfaceMessage

	// TODO: Sync map is not needed as it is handled single threaded
	GnbUpUes sync.Map

	WaitGrp sync.WaitGroup

	GnbUeNgapId int64
	AmfUeNgapId int64

	// NGAP API 핸들러
	NGAPHandler *ngap_api.NGAPHandlerImpl
}

// NewGnbCpUeAPI는 새로운 GnbCpUeAPI 인스턴스를 생성합니다.
func NewGnbCpUeAPI(ngapId int64, gnb *GNodeB, amf *GnbAmf) *GnbCpUeAPI {
	gnbue := GnbCpUeAPI{}
	gnbue.GnbUeNgapId = ngapId
	gnbue.Amf = amf
	gnbue.Gnb = gnb
	gnbue.ReadChan = make(chan common.InterfaceMessage, 5)
	gnbue.Log = logger.GNodeBLog.With("subcategory", "GnbCpUeAPI", logger.FieldGnbUeNgapId, ngapId)

	// NGAP API 핸들러 생성
	gnbHandler := &GnbAPIHandler{gnbue: &gnbue}
	gnbue.NGAPHandler = ngap_api.NewNGAPHandler(nil, gnbHandler)

	gnbue.Log.Debugln("API context created")
	return &gnbue
}

// GetGnbUpUe returns the GnbUpUe instance corresponding to provided PDU Sess ID
func (ctx *GnbCpUeAPI) GetGnbUpUe(pduSessId int64) (*GnbUpUe, error) {
	ctx.Log.Infoln("fetching GnbUpUe for pduSessId:", pduSessId)
	val, ok := ctx.GnbUpUes.Load(pduSessId)
	if ok {
		return val.(*GnbUpUe), nil
	} else {
		return nil, fmt.Errorf("key not present: %v", pduSessId)
	}
}

// AddGnbUpUe adds the GnbUpUe instance corresponding to provided PDU Sess ID
func (ctx *GnbCpUeAPI) AddGnbUpUe(pduSessId int64, gnbue *GnbUpUe) {
	ctx.Log.Infoln("adding new GnbUpUe for PDU Sess ID:", pduSessId)
	ctx.GnbUpUes.Store(pduSessId, gnbue)
}

// RemoveGnbUpUe removes the GnbUpUe instance corresponding to provided PDU
// sess ID from the map
func (ctx *GnbCpUeAPI) RemoveGnbUpUe(pduSessId int64) {
	ctx.Log.Infoln("deleting GnbUpUe for pduSessId:", pduSessId)
	ctx.GnbUpUes.Delete(pduSessId)
}

// GnbAPIHandler는 gNB 측 NGAP API 핸들러 구현체입니다.
type GnbAPIHandler struct {
	gnbue *GnbCpUeAPI
}

// NG Setup 절차 (비활성화 - 내부 함수 호출에서는 불필요)
/*
func (h *GnbAPIHandler) ProcessNGSetup(request *ngap_api.NGSetupRequest) (*ngap_api.NGSetupResponse, error) {
	h.gnbue.Log.Infoln("Processing NG Setup Request via API")

	// NG Setup 요청 처리 로직
	response := &ngap_api.NGSetupResponse{
		AMFName: &ngapType.AMFName{
			Value: "AMF-API",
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

func (h *GnbAPIHandler) ProcessNGReset(request *ngap_api.NGResetRequest) (*ngap_api.NGResetResponse, error) {
	h.gnbue.Log.Infoln("Processing NG Reset Request via API")

	response := &ngap_api.NGResetResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessNGResetAcknowledge(request *ngap_api.NGResetAcknowledgeRequest) (*ngap_api.NGResetAcknowledgeResponse, error) {
	h.gnbue.Log.Infoln("Processing NG Reset Acknowledge via API")

	response := &ngap_api.NGResetAcknowledgeResponse{}

	return response, nil
}
*/

// UE Context 절차
func (h *GnbAPIHandler) ProcessInitialUEMessage(request *ngap_api.InitialUEMessageRequest) (*ngap_api.InitialUEMessageResponse, error) {
	h.gnbue.Log.Infoln("Processing Initial UE Message via API")

	// AMF UE NGAP ID 할당
	h.gnbue.AmfUeNgapId = 1 // 실제로는 AMF에서 할당된 값 사용

	response := &ngap_api.InitialUEMessageResponse{
		AMFUENGAPID: &ngapType.AMFUENGAPID{
			Value: h.gnbue.AmfUeNgapId,
		},
		RANPagingPriority:      nil,
		NASPDU:                 nil,
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessDownlinkNASTransport(request *ngap_api.DownlinkNASTransportRequest) (*ngap_api.DownlinkNASTransportResponse, error) {
	h.gnbue.Log.Infoln("Processing Downlink NAS Transport via API")

	// NAS PDU를 UE로 전달
	if request.NASPDU != nil {
		var pdus common.NasPduList
		pdus = append(pdus, request.NASPDU.Value)
		SendToUeAPI(h.gnbue, common.DL_INFO_TRANSFER_EVENT, pdus, 0)
	}

	response := &ngap_api.DownlinkNASTransportResponse{
		RANPagingPriority:      nil,
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessUplinkNASTransport(request *ngap_api.UplinkNASTransportRequest) (*ngap_api.UplinkNASTransportResponse, error) {
	h.gnbue.Log.Infoln("Processing Uplink NAS Transport via API")

	response := &ngap_api.UplinkNASTransportResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessInitialContextSetup(request *ngap_api.InitialContextSetupRequest) (*ngap_api.InitialContextSetupResponse, error) {
	h.gnbue.Log.Infoln("Processing Initial Context Setup via API")

	// AMF UE NGAP ID 설정
	if request.AMFUENGAPID != nil {
		h.gnbue.AmfUeNgapId = request.AMFUENGAPID.Value
	}

	// NAS PDU를 UE로 전달
	if request.NASPDU != nil {
		var pdus common.NasPduList
		pdus = append(pdus, request.NASPDU.Value)
		SendToUeAPI(h.gnbue, common.DL_INFO_TRANSFER_EVENT, pdus, 0)
	}

	// PDU Session Resource Setup 처리
	if request.PDUSessionResourceSetupListCxtReq != nil {
		// PDU Session Resource Setup 처리 로직
		h.gnbue.Log.Infoln("Processing PDU Session Resource Setup List")
	}

	response := &ngap_api.InitialContextSetupResponse{
		AMFUENGAPID: &ngapType.AMFUENGAPID{
			Value: h.gnbue.AmfUeNgapId,
		},
		RANUENGAPID: &ngapType.RANUENGAPID{
			Value: h.gnbue.GnbUeNgapId,
		},
		PDUSessionResourceSetupListCxtRes:         nil,
		PDUSessionResourceFailedToSetupListCxtRes: nil,
		CriticalityDiagnostics:                    nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessInitialContextSetupFailure(request *ngap_api.InitialContextSetupFailureRequest) (*ngap_api.InitialContextSetupFailureResponse, error) {
	h.gnbue.Log.Infoln("Processing Initial Context Setup Failure via API")

	response := &ngap_api.InitialContextSetupFailureResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessUEContextReleaseRequest(request *ngap_api.UEContextReleaseRequest) (*ngap_api.UEContextReleaseResponse, error) {
	h.gnbue.Log.Infoln("Processing UE Context Release Request via API")

	response := &ngap_api.UEContextReleaseResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessUEContextReleaseCommand(request *ngap_api.UEContextReleaseCommandRequest) (*ngap_api.UEContextReleaseCommandResponse, error) {
	h.gnbue.Log.Infoln("Processing UE Context Release Command via API")

	response := &ngap_api.UEContextReleaseCommandResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessUEContextReleaseComplete(request *ngap_api.UEContextReleaseCompleteRequest) (*ngap_api.UEContextReleaseCompleteResponse, error) {
	h.gnbue.Log.Infoln("Processing UE Context Release Complete via API")

	response := &ngap_api.UEContextReleaseCompleteResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessUEContextModificationRequest(request *ngap_api.UEContextModificationRequest) (*ngap_api.UEContextModificationResponse, error) {
	h.gnbue.Log.Infoln("Processing UE Context Modification Request via API")

	response := &ngap_api.UEContextModificationResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessUEContextModificationResponse(request *ngap_api.UEContextModificationResponseRequest) (*ngap_api.UEContextModificationResponseResponse, error) {
	h.gnbue.Log.Infoln("Processing UE Context Modification Response via API")

	response := &ngap_api.UEContextModificationResponseResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessUEContextModificationFailure(request *ngap_api.UEContextModificationFailureRequest) (*ngap_api.UEContextModificationFailureResponse, error) {
	h.gnbue.Log.Infoln("Processing UE Context Modification Failure via API")

	response := &ngap_api.UEContextModificationFailureResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// PDU Session 절차
func (h *GnbAPIHandler) ProcessPDUSessionResourceSetup(request *ngap_api.PDUSessionResourceSetupRequest) (*ngap_api.PDUSessionResourceSetupResponse, error) {
	h.gnbue.Log.Infoln("Processing PDU Session Resource Setup via API")

	response := &ngap_api.PDUSessionResourceSetupResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessPDUSessionResourceRelease(request *ngap_api.PDUSessionResourceReleaseRequest) (*ngap_api.PDUSessionResourceReleaseResponse, error) {
	h.gnbue.Log.Infoln("Processing PDU Session Resource Release via API")

	response := &ngap_api.PDUSessionResourceReleaseResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessPDUSessionResourceModify(request *ngap_api.PDUSessionResourceModifyRequest) (*ngap_api.PDUSessionResourceModifyResponse, error) {
	h.gnbue.Log.Infoln("Processing PDU Session Resource Modify via API")

	response := &ngap_api.PDUSessionResourceModifyResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessPDUSessionResourceModifyIndication(request *ngap_api.PDUSessionResourceModifyIndicationRequest) (*ngap_api.PDUSessionResourceModifyIndicationResponse, error) {
	h.gnbue.Log.Infoln("Processing PDU Session Resource Modify Indication via API")

	response := &ngap_api.PDUSessionResourceModifyIndicationResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessPDUSessionResourceNotify(request *ngap_api.PDUSessionResourceNotifyRequest) (*ngap_api.PDUSessionResourceNotifyResponse, error) {
	h.gnbue.Log.Infoln("Processing PDU Session Resource Notify via API")

	response := &ngap_api.PDUSessionResourceNotifyResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Handover 절차
func (h *GnbAPIHandler) ProcessHandoverRequired(request *ngap_api.HandoverRequiredRequest) (*ngap_api.HandoverRequiredResponse, error) {
	h.gnbue.Log.Infoln("Processing Handover Required via API")

	response := &ngap_api.HandoverRequiredResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessHandoverRequest(request *ngap_api.HandoverRequest) (*ngap_api.HandoverRequestResponse, error) {
	h.gnbue.Log.Infoln("Processing Handover Request via API")

	response := &ngap_api.HandoverRequestResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessHandoverRequestAcknowledge(request *ngap_api.HandoverRequestAcknowledgeRequest) (*ngap_api.HandoverRequestAcknowledgeResponse, error) {
	h.gnbue.Log.Infoln("Processing Handover Request Acknowledge via API")

	response := &ngap_api.HandoverRequestAcknowledgeResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessHandoverFailure(request *ngap_api.HandoverFailureRequest) (*ngap_api.HandoverFailureResponse, error) {
	h.gnbue.Log.Infoln("Processing Handover Failure via API")

	response := &ngap_api.HandoverFailureResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessHandoverNotify(request *ngap_api.HandoverNotifyRequest) (*ngap_api.HandoverNotifyResponse, error) {
	h.gnbue.Log.Infoln("Processing Handover Notify via API")

	response := &ngap_api.HandoverNotifyResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessHandoverCancel(request *ngap_api.HandoverCancelRequest) (*ngap_api.HandoverCancelResponse, error) {
	h.gnbue.Log.Infoln("Processing Handover Cancel via API")

	response := &ngap_api.HandoverCancelResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessHandoverCancelAcknowledge(request *ngap_api.HandoverCancelAcknowledgeRequest) (*ngap_api.HandoverCancelAcknowledgeResponse, error) {
	h.gnbue.Log.Infoln("Processing Handover Cancel Acknowledge via API")

	response := &ngap_api.HandoverCancelAcknowledgeResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Path Switch 절차
func (h *GnbAPIHandler) ProcessPathSwitchRequest(request *ngap_api.PathSwitchRequest) (*ngap_api.PathSwitchResponse, error) {
	h.gnbue.Log.Infoln("Processing Path Switch Request via API")

	response := &ngap_api.PathSwitchResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessPathSwitchRequestAcknowledge(request *ngap_api.PathSwitchRequestAcknowledgeRequest) (*ngap_api.PathSwitchRequestAcknowledgeResponse, error) {
	h.gnbue.Log.Infoln("Processing Path Switch Request Acknowledge via API")

	response := &ngap_api.PathSwitchRequestAcknowledgeResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessPathSwitchRequestFailure(request *ngap_api.PathSwitchRequestFailureRequest) (*ngap_api.PathSwitchRequestFailureResponse, error) {
	h.gnbue.Log.Infoln("Processing Path Switch Request Failure via API")

	response := &ngap_api.PathSwitchRequestFailureResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// RRC 절차
func (h *GnbAPIHandler) ProcessUERadioCapabilityCheckRequest(request *ngap_api.UERadioCapabilityCheckRequest) (*ngap_api.UERadioCapabilityCheckResponse, error) {
	h.gnbue.Log.Infoln("Processing UE Radio Capability Check Request via API")

	response := &ngap_api.UERadioCapabilityCheckResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessUERadioCapabilityCheckResponse(request *ngap_api.UERadioCapabilityCheckResponseRequest) (*ngap_api.UERadioCapabilityCheckResponseResponse, error) {
	h.gnbue.Log.Infoln("Processing UE Radio Capability Check Response via API")

	response := &ngap_api.UERadioCapabilityCheckResponseResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessUERadioCapabilityInfoIndication(request *ngap_api.UERadioCapabilityInfoIndicationRequest) (*ngap_api.UERadioCapabilityInfoIndicationResponse, error) {
	h.gnbue.Log.Infoln("Processing UE Radio Capability Info Indication via API")

	response := &ngap_api.UERadioCapabilityInfoIndicationResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessRRCInactiveTransitionReport(request *ngap_api.RRCInactiveTransitionReportRequest) (*ngap_api.RRCInactiveTransitionReportResponse, error) {
	h.gnbue.Log.Infoln("Processing RRC Inactive Transition Report via API")

	response := &ngap_api.RRCInactiveTransitionReportResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Location 절차
func (h *GnbAPIHandler) ProcessLocationReport(request *ngap_api.LocationReportRequest) (*ngap_api.LocationReportResponse, error) {
	h.gnbue.Log.Infoln("Processing Location Report via API")

	response := &ngap_api.LocationReportResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessLocationReportingFailureIndication(request *ngap_api.LocationReportingFailureIndicationRequest) (*ngap_api.LocationReportingFailureIndicationResponse, error) {
	h.gnbue.Log.Infoln("Processing Location Reporting Failure Indication via API")

	response := &ngap_api.LocationReportingFailureIndicationResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Configuration 절차
func (h *GnbAPIHandler) ProcessRANConfigurationUpdate(request *ngap_api.RANConfigurationUpdateRequest) (*ngap_api.RANConfigurationUpdateResponse, error) {
	h.gnbue.Log.Infoln("Processing RAN Configuration Update via API")

	response := &ngap_api.RANConfigurationUpdateResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessRANConfigurationUpdateAcknowledge(request *ngap_api.RANConfigurationUpdateAcknowledgeRequest) (*ngap_api.RANConfigurationUpdateAcknowledgeResponse, error) {
	h.gnbue.Log.Infoln("Processing RAN Configuration Update Acknowledge via API")

	response := &ngap_api.RANConfigurationUpdateAcknowledgeResponse{}

	return response, nil
}

func (h *GnbAPIHandler) ProcessRANConfigurationUpdateFailure(request *ngap_api.RANConfigurationUpdateFailureRequest) (*ngap_api.RANConfigurationUpdateFailureResponse, error) {
	h.gnbue.Log.Infoln("Processing RAN Configuration Update Failure via API")

	response := &ngap_api.RANConfigurationUpdateFailureResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessAMFConfigurationUpdate(request *ngap_api.AMFConfigurationUpdateRequest) (*ngap_api.AMFConfigurationUpdateResponse, error) {
	h.gnbue.Log.Infoln("Processing AMF Configuration Update via API")

	response := &ngap_api.AMFConfigurationUpdateResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessAMFConfigurationUpdateAcknowledge(request *ngap_api.AMFConfigurationUpdateAcknowledgeRequest) (*ngap_api.AMFConfigurationUpdateAcknowledgeResponse, error) {
	h.gnbue.Log.Infoln("Processing AMF Configuration Update Acknowledge via API")

	response := &ngap_api.AMFConfigurationUpdateAcknowledgeResponse{}

	return response, nil
}

func (h *GnbAPIHandler) ProcessAMFConfigurationUpdateFailure(request *ngap_api.AMFConfigurationUpdateFailureRequest) (*ngap_api.AMFConfigurationUpdateFailureResponse, error) {
	h.gnbue.Log.Infoln("Processing AMF Configuration Update Failure via API")

	response := &ngap_api.AMFConfigurationUpdateFailureResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Transport 절차
func (h *GnbAPIHandler) ProcessUplinkRANStatusTransfer(request *ngap_api.UplinkRANStatusTransferRequest) (*ngap_api.UplinkRANStatusTransferResponse, error) {
	h.gnbue.Log.Infoln("Processing Uplink RAN Status Transfer via API")

	response := &ngap_api.UplinkRANStatusTransferResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessUplinkRANConfigurationTransfer(request *ngap_api.UplinkRANConfigurationTransferRequest) (*ngap_api.UplinkRANConfigurationTransferResponse, error) {
	h.gnbue.Log.Infoln("Processing Uplink RAN Configuration Transfer via API")

	response := &ngap_api.UplinkRANConfigurationTransferResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessUplinkUEAssociatedNRPPaTransport(request *ngap_api.UplinkUEAssociatedNRPPaTransportRequest) (*ngap_api.UplinkUEAssociatedNRPPaTransportResponse, error) {
	h.gnbue.Log.Infoln("Processing Uplink UE Associated NRPPa Transport via API")

	response := &ngap_api.UplinkUEAssociatedNRPPaTransportResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessUplinkNonUEAssociatedNRPPaTransport(request *ngap_api.UplinkNonUEAssociatedNRPPaTransportRequest) (*ngap_api.UplinkNonUEAssociatedNRPPaTransportResponse, error) {
	h.gnbue.Log.Infoln("Processing Uplink Non-UE Associated NRPPa Transport via API")

	response := &ngap_api.UplinkNonUEAssociatedNRPPaTransportResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessDownlinkUEAssociatedNRPPaTransport(request *ngap_api.DownlinkUEAssociatedNRPPaTransportRequest) (*ngap_api.DownlinkUEAssociatedNRPPaTransportResponse, error) {
	h.gnbue.Log.Infoln("Processing Downlink UE Associated NRPPa Transport via API")

	response := &ngap_api.DownlinkUEAssociatedNRPPaTransportResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessDownlinkNonUEAssociatedNRPPaTransport(request *ngap_api.DownlinkNonUEAssociatedNRPPaTransportRequest) (*ngap_api.DownlinkNonUEAssociatedNRPPaTransportResponse, error) {
	h.gnbue.Log.Infoln("Processing Downlink Non-UE Associated NRPPa Transport via API")

	response := &ngap_api.DownlinkNonUEAssociatedNRPPaTransportResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Paging 절차
func (h *GnbAPIHandler) ProcessPaging(request *ngap_api.PagingRequest) (*ngap_api.PagingResponse, error) {
	h.gnbue.Log.Infoln("Processing Paging via API")

	response := &ngap_api.PagingResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Overload 절차
func (h *GnbAPIHandler) ProcessOverloadStart(request *ngap_api.OverloadStartRequest) (*ngap_api.OverloadStartResponse, error) {
	h.gnbue.Log.Infoln("Processing Overload Start via API")

	response := &ngap_api.OverloadStartResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessOverloadStop(request *ngap_api.OverloadStopRequest) (*ngap_api.OverloadStopResponse, error) {
	h.gnbue.Log.Infoln("Processing Overload Stop via API")

	response := &ngap_api.OverloadStopResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Trace 절차
func (h *GnbAPIHandler) ProcessDeactivateTrace(request *ngap_api.DeactivateTraceRequest) (*ngap_api.DeactivateTraceResponse, error) {
	h.gnbue.Log.Infoln("Processing Deactivate Trace via API")

	response := &ngap_api.DeactivateTraceResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessTraceStart(request *ngap_api.TraceStartRequest) (*ngap_api.TraceStartResponse, error) {
	h.gnbue.Log.Infoln("Processing Trace Start via API")

	response := &ngap_api.TraceStartResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessTraceFailureIndication(request *ngap_api.TraceFailureIndicationRequest) (*ngap_api.TraceFailureIndicationResponse, error) {
	h.gnbue.Log.Infoln("Processing Trace Failure Indication via API")

	response := &ngap_api.TraceFailureIndicationResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// PWS (Public Warning System) 절차
func (h *GnbAPIHandler) ProcessWriteReplaceWarningRequest(request *ngap_api.WriteReplaceWarningRequest) (*ngap_api.WriteReplaceWarningResponse, error) {
	h.gnbue.Log.Infoln("Processing Write Replace Warning Request via API")

	response := &ngap_api.WriteReplaceWarningResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessPWSFailureIndication(request *ngap_api.PWSFailureIndicationRequest) (*ngap_api.PWSFailureIndicationResponse, error) {
	h.gnbue.Log.Infoln("Processing PWS Failure Indication via API")

	response := &ngap_api.PWSFailureIndicationResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessPWSRestartIndication(request *ngap_api.PWSRestartIndicationRequest) (*ngap_api.PWSRestartIndicationResponse, error) {
	h.gnbue.Log.Infoln("Processing PWS Restart Indication via API")

	response := &ngap_api.PWSRestartIndicationResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// AMF Status 절차
func (h *GnbAPIHandler) ProcessAMFStatusIndication(request *ngap_api.AMFStatusIndicationRequest) (*ngap_api.AMFStatusIndicationResponse, error) {
	h.gnbue.Log.Infoln("Processing AMF Status Indication via API")

	response := &ngap_api.AMFStatusIndicationResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// UE TNLA Binding 절차
func (h *GnbAPIHandler) ProcessUETNLABindingReleaseRequest(request *ngap_api.UETNLABindingReleaseRequest) (*ngap_api.UETNLABindingReleaseResponse, error) {
	h.gnbue.Log.Infoln("Processing UE TNLA Binding Release Request via API")

	response := &ngap_api.UETNLABindingReleaseResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Reroute NAS 절차
func (h *GnbAPIHandler) ProcessRerouteNASRequest(request *ngap_api.RerouteNASRequest) (*ngap_api.RerouteNASResponse, error) {
	h.gnbue.Log.Infoln("Processing Reroute NAS Request via API")

	response := &ngap_api.RerouteNASResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Secondary RAT Data Usage 절차
func (h *GnbAPIHandler) ProcessSecondaryRATDataUsageReport(request *ngap_api.SecondaryRATDataUsageReportRequest) (*ngap_api.SecondaryRATDataUsageReportResponse, error) {
	h.gnbue.Log.Infoln("Processing Secondary RAT Data Usage Report via API")

	response := &ngap_api.SecondaryRATDataUsageReportResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// Private Message 절차
func (h *GnbAPIHandler) ProcessPrivateMessage(request *ngap_api.PrivateMessageRequest) (*ngap_api.PrivateMessageResponse, error) {
	h.gnbue.Log.Infoln("Processing Private Message via API")

	response := &ngap_api.PrivateMessageResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// 기타 절차
func (h *GnbAPIHandler) ProcessNASNonDeliveryIndication(request *ngap_api.NASNonDeliveryIndicationRequest) (*ngap_api.NASNonDeliveryIndicationResponse, error) {
	h.gnbue.Log.Infoln("Processing NAS Non-Delivery Indication via API")

	response := &ngap_api.NASNonDeliveryIndicationResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessErrorIndication(request *ngap_api.ErrorIndicationRequest) (*ngap_api.ErrorIndicationResponse, error) {
	h.gnbue.Log.Infoln("Processing Error Indication via API")

	response := &ngap_api.ErrorIndicationResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

func (h *GnbAPIHandler) ProcessCellTrafficTrace(request *ngap_api.CellTrafficTraceRequest) (*ngap_api.CellTrafficTraceResponse, error) {
	h.gnbue.Log.Infoln("Processing Cell Traffic Trace via API")

	response := &ngap_api.CellTrafficTraceResponse{
		CriticalityDiagnostics: nil,
	}

	return response, nil
}

// SendToUeAPI는 UE로 메시지를 전송하는 API 버전 함수입니다.
func SendToUeAPI(gnbue *GnbCpUeAPI, event common.EventType, nasPdus common.NasPduList, id uint64) {
	msg := &common.UuMessage{}
	msg.Event = event
	msg.NasPdus = nasPdus
	msg.Id = id
	gnbue.WriteUeChan <- msg
}

// HandleInitialUEMessageAPI는 NGAP API를 사용하여 Initial UE Message를 처리합니다.
func HandleInitialUEMessageAPI(gnbue *GnbCpUeAPI, intfcMsg common.InterfaceMessage) {
	msg := intfcMsg.(*common.UuMessage)

	// NGAP API를 사용하여 Initial UE Message 요청 생성
	request := &ngap_api.InitialUEMessageRequest{
		RANUENGAPID: &ngapType.RANUENGAPID{
			Value: gnbue.GnbUeNgapId,
		},
		NASPDU: &ngapType.NASPDU{
			Value: msg.NasPdus[0],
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

	// NGAP API 핸들러를 통해 처리
	ctx := context.Background()
	response, err := gnbue.NGAPHandler.HandleInitialUEMessage(ctx, request)
	if err != nil {
		gnbue.Log.Errorln("HandleInitialUEMessage failed:", err)
		return
	}

	gnbue.Log.Debugln("sent Initial UE Message via API, AMF UE NGAP ID:", response.AMFUENGAPID.Value)
}

// HandleDownlinkNasTransportAPI는 NGAP API를 사용하여 Downlink NAS Transport를 처리합니다.
func HandleDownlinkNasTransportAPI(gnbue *GnbCpUeAPI, intfcMsg common.InterfaceMessage) {
	_ = intfcMsg.(*common.N2Message) // 타입 확인용

	// NGAP PDU에서 NAS PDU 추출 (실제 구현에서는 NGAP PDU 파싱 필요)
	// 여기서는 예시로 빈 NAS PDU 사용
	nasPdu := []byte{} // 실제로는 NGAP PDU에서 추출

	// NGAP API를 사용하여 Downlink NAS Transport 요청 생성
	request := &ngap_api.DownlinkNASTransportRequest{
		AMFUENGAPID: &ngapType.AMFUENGAPID{
			Value: gnbue.AmfUeNgapId,
		},
		RANUENGAPID: &ngapType.RANUENGAPID{
			Value: gnbue.GnbUeNgapId,
		},
		NASPDU: &ngapType.NASPDU{
			Value: nasPdu,
		},
	}

	// NGAP API 핸들러를 통해 처리
	ctx := context.Background()
	_, err := gnbue.NGAPHandler.HandleDownlinkNASTransport(ctx, request)
	if err != nil {
		gnbue.Log.Errorln("HandleDownlinkNASTransport failed:", err)
		return
	}

	gnbue.Log.Debugln("processed Downlink NAS Transport via API")
}
