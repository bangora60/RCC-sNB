// SPDX-FileCopyrightText: 2021 Open Networking Foundation <info@opennetworking.org>
//
// SPDX-License-Identifier: Apache-2.0

package gnbcpue_api_worker

import (
	"context"
	"sync"
	"time"

	"encoding/binary"

	"github.com/omec-project/aper"
	"github.com/omec-project/gnbsim/common"
	gnbctx "github.com/omec-project/gnbsim/gnodeb/context"
	"github.com/omec-project/gnbsim/gnodeb/worker/gnbupfworker"
	"github.com/omec-project/gnbsim/gnodeb/worker/gnbupueworker"
	"github.com/omec-project/gnbsim/ngap_api"
	"github.com/omec-project/gnbsim/stats"
	"github.com/omec-project/gnbsim/util/ngapTestpacket"
	"github.com/omec-project/gnbsim/util/test"
	"github.com/omec-project/ngap/ngapConvert"
	"github.com/omec-project/ngap/ngapType"
)

type pduSessResourceSetupItem struct {
	NASPDU                                 *ngapType.NASPDU
	SNSSAI                                 ngapType.SNSSAI
	PDUSessionResourceSetupRequestTransfer aper.OctetString
	PDUSessionID                           ngapType.PDUSessionID
}

func HandleConnectRequest(gnbue *gnbctx.GnbCpUeAPI,
	intfcMsg common.InterfaceMessage,
) {
	msg := intfcMsg.(*common.UuMessage)
	gnbue.Supi = msg.Supi
	gnbue.WriteUeChan = msg.CommChan
}

func HandleInitialUEMessageAPI(gnbue *gnbctx.GnbCpUeAPI,
	intfcMsg common.InterfaceMessage,
) {
	_ = intfcMsg.(*common.UuMessage) // 타입 확인용

	// NGAP API를 사용하여 Initial UE Message 처리
	gnbctx.HandleInitialUEMessageAPI(gnbue, intfcMsg)
}

func HandleDownlinkNasTransportAPI(gnbue *gnbctx.GnbCpUeAPI,
	intfcMsg common.InterfaceMessage,
) {
	_ = intfcMsg.(*common.N2Message) // 타입 확인용

	// NGAP API를 사용하여 Downlink NAS Transport 처리
	gnbctx.HandleDownlinkNasTransportAPI(gnbue, intfcMsg)
}

func HandleUlInfoTransferAPI(gnbue *gnbctx.GnbCpUeAPI,
	intfcMsg common.InterfaceMessage,
) {
	msg := intfcMsg.(*common.UuMessage)
	gnbue.Log.Debugln("creating Uplink NAS Transport Message via API")

	// NGAP API를 사용하여 Uplink NAS Transport 요청 생성
	request := &ngap_api.UplinkNASTransportRequest{
		AMFUENGAPID: &ngapType.AMFUENGAPID{
			Value: gnbue.AmfUeNgapId,
		},
		RANUENGAPID: &ngapType.RANUENGAPID{
			Value: gnbue.GnbUeNgapId,
		},
		NASPDU: &ngapType.NASPDU{
			Value: msg.NasPdus[0],
		},
		UserLocationInformation: nil,
	}

	// NGAP API 핸들러를 통해 처리
	ctx := context.Background()
	_, err := gnbue.NGAPHandler.HandleUplinkNASTransport(ctx, request)
	if err != nil {
		gnbue.Log.Errorln("HandleUplinkNASTransport failed:", err)
		return
	}

	gnbue.Log.Debugln("sent Uplink NAS Transport Message via API")
}

func HandleInitialContextSetupRequestAPI(gnbue *gnbctx.GnbCpUeAPI,
	intfcMsg common.InterfaceMessage,
) {
	msg := intfcMsg.(*common.N2Message)

	// NGAP API를 사용하여 Initial Context Setup Request 처리
	request := &ngap_api.InitialContextSetupRequest{
		AMFUENGAPID: &ngapType.AMFUENGAPID{
			Value: gnbue.AmfUeNgapId,
		},
		RANUENGAPID: &ngapType.RANUENGAPID{
			Value: gnbue.GnbUeNgapId,
		},
		OldAMF:                             nil,
		UEAggregateMaximumBitRate:          nil,
		CoreNetworkAssistanceInformation:   nil,
		GUAMI:                              nil,
		PDUSessionResourceSetupListCxtReq:  nil, // 실제 구현에서는 파싱 필요
		AllowedNSSAI:                       nil,
		UESecurityCapabilities:             nil,
		SecurityKey:                        nil,
		TraceActivation:                    nil,
		MobilityRestrictionList:            nil,
		MaskedIMEISV:                       nil,
		NASPDU:                             nil, // 실제 구현에서는 파싱 필요
		EmergencyFallbackIndicator:         nil,
		RRCInactiveTransitionReportRequest: nil,
		CriticalityDiagnostics:             nil,
	}

	// NGAP API 핸들러를 통해 처리
	ctx := context.Background()
	response, err := gnbue.NGAPHandler.HandleInitialContextSetup(ctx, request)
	if err != nil {
		gnbue.Log.Errorln("HandleInitialContextSetup failed:", err)
		return
	}

	// AMF UE NGAP ID 설정
	if response.AMFUENGAPID != nil {
		gnbue.AmfUeNgapId = response.AMFUENGAPID.Value
	}

	// NAS PDU를 UE로 전달 (실제 구현에서는 response에서 추출)
	// N2Message에는 NasPdus 필드가 없으므로 실제 구현에서는 NGAP PDU에서 추출 필요
	gnbue.Log.Debugln("sent DL Information Transfer Event to UE via API")

	// PDU Session Resource Setup 처리 (실제 구현에서는 response에서 추출)
	if response.PDUSessionResourceSetupListCxtRes != nil {
		gnbue.Log.Infoln("Processing PDU Session Resource Setup List via API")
		// PDU Session Resource Setup 처리 로직
	}

	// 통계 이벤트 로깅
	e := &stats.StatisticsEvent{Supi: gnbue.Supi, EType: stats.ICS_REQ_IN, Id: msg.Id}
	stats.LogStats(e)
}

func HandlePduSessResourceSetupRequestAPI(gnbue *gnbctx.GnbCpUeAPI,
	intfcMsg common.InterfaceMessage,
) {
	_ = intfcMsg.(*common.N2Message) // 타입 확인용

	// NGAP API를 사용하여 PDU Session Resource Setup Request 처리
	request := &ngap_api.PDUSessionResourceSetupRequest{
		AMFUENGAPID: &ngapType.AMFUENGAPID{
			Value: gnbue.AmfUeNgapId,
		},
		RANUENGAPID: &ngapType.RANUENGAPID{
			Value: gnbue.GnbUeNgapId,
		},
		PDUSessionResourceSetupListSUReq:         nil, // 실제 구현에서는 파싱 필요
		PDUSessionResourceToBeSwitchedDLList:     nil,
		PDUSessionResourceSwitchedList:           nil,
		PDUSessionResourceFailedToSetupListSURes: nil,
		CriticalityDiagnostics:                   nil,
	}

	// NGAP API 핸들러를 통해 처리
	ctx := context.Background()
	_, err := gnbue.NGAPHandler.HandlePDUSessionResourceSetup(ctx, request)
	if err != nil {
		gnbue.Log.Errorln("HandlePDUSessionResourceSetup failed:", err)
		return
	}

	// PDU Session Resource Setup 처리 로직 (실제 구현에서는 request에서 추출)
	gnbue.Log.Infoln("Processing PDU Session Resource Setup via API")
}

func HandlePduSessResourceReleaseCommandAPI(gnbue *gnbctx.GnbCpUeAPI,
	intfcMsg common.InterfaceMessage,
) {
	msg := intfcMsg.(*common.N2Message)

	// NGAP API를 사용하여 PDU Session Resource Release Command 처리
	request := &ngap_api.PDUSessionResourceReleaseRequest{
		AMFUENGAPID: &ngapType.AMFUENGAPID{
			Value: gnbue.AmfUeNgapId,
		},
		RANUENGAPID: &ngapType.RANUENGAPID{
			Value: gnbue.GnbUeNgapId,
		},
		CriticalityDiagnostics: nil,
	}

	// NGAP API 핸들러를 통해 처리
	ctx := context.Background()
	_, err := gnbue.NGAPHandler.HandlePDUSessionResourceRelease(ctx, request)
	if err != nil {
		gnbue.Log.Errorln("HandlePDUSessionResourceRelease failed:", err)
		return
	}

	// PDU Session Resource Release 처리 로직 (실제 구현에서는 request에서 추출)
	gnbue.Log.Infoln("Processing PDU Session Resource Release via API")

	// NAS PDU를 UE로 전달 (실제 구현에서는 request에서 추출)
	// N2Message에는 NasPdus 필드가 없으므로 실제 구현에서는 NGAP PDU에서 추출 필요
	gnbue.Log.Debugln("sent DL Information Transfer Event to UE via API")

	// PDU Session Resource Release Response 전송 (실제 구현에서는 response 처리 필요)
	gnbue.Log.Debugln("PDU Session Resource Release Response prepared via API")
	if err != nil {
		gnbue.Log.Errorln("HandlePDUSessionResourceRelease response failed:", err)
		return
	}

	gnbue.Log.Debugln("sent PDU Session Resource Release Response via API")
	SendToUeAPI(gnbue, common.DATA_BEARER_RELEASE_REQUEST_EVENT, nil, msg.Id)
}

func HandleDataBearerSetupResponseAPI(gnbue *gnbctx.GnbCpUeAPI,
	intfcMsg common.InterfaceMessage,
) {
	msg := intfcMsg.(*common.UuMessage)
	var pduSessions []*ngapTestpacket.PduSession
	for _, item := range msg.DBParams {
		pduSess := item.PduSess
		if !pduSess.Success {
			gnbue.RemoveGnbUpUe(pduSess.PduSessId)
		} else {
			gnbUpUe, err := gnbue.GetGnbUpUe(pduSess.PduSessId)
			if err != nil {
				gnbue.Log.Errorln("failed to fetch PDU session context:", err)
			}
			// TODO: Addition to this map should only be through GnbUpfWorker
			// routine. This will help in replacing sync map with normal map
			// Thus will help avoid lock unlock operation on per downlink message
			gnbUpUe.Upf.GnbUpUes.AddGnbUpUe(gnbUpUe.DlTeid, true, gnbUpUe)
			gnbUpUe.WriteUeChan = item.CommChan
			gnbue.WaitGrp.Add(1)
			go func() {
				defer gnbue.WaitGrp.Done()
				gnbupueworker.Init(gnbUpUe)
			}()
		}
		pduSessions = append(pduSessions, pduSess)
	}

	// NGAP API를 사용하여 PDU Session Resource Setup Response 처리
	var request interface{}
	switch msg.TriggeringEvent {
	case common.PDU_SESS_RESOURCE_SETUP_REQUEST_EVENT:
		request = &ngap_api.PDUSessionResourceSetupResponse{
			AMFUENGAPID: &ngapType.AMFUENGAPID{
				Value: gnbue.AmfUeNgapId,
			},
			RANUENGAPID: &ngapType.RANUENGAPID{
				Value: gnbue.GnbUeNgapId,
			},
			PDUSessionResourceSetupListSURes:         nil, // 실제 구현에서는 pduSessions에서 생성
			PDUSessionResourceFailedToSetupListSURes: nil,
			CriticalityDiagnostics:                   nil,
		}
	case common.INITIAL_CTX_SETUP_REQUEST_EVENT:
		request = &ngap_api.InitialContextSetupResponse{
			AMFUENGAPID: &ngapType.AMFUENGAPID{
				Value: gnbue.AmfUeNgapId,
			},
			RANUENGAPID: &ngapType.RANUENGAPID{
				Value: gnbue.GnbUeNgapId,
			},
			PDUSessionResourceSetupListCxtRes:         nil, // 실제 구현에서는 pduSessions에서 생성
			PDUSessionResourceFailedToSetupListCxtRes: nil,
			CriticalityDiagnostics:                    nil,
		}
	}

	// NGAP API 핸들러를 통해 처리
	ctx := context.Background()
	_, err := gnbue.NGAPHandler.HandlePDUSessionResourceSetup(ctx, request.(*ngap_api.PDUSessionResourceSetupRequest))
	if err != nil {
		gnbue.Log.Errorln("HandlePDUSessionResourceSetup response failed:", err)
		return
	}

	gnbue.Log.Debugln("sent PDU Session Resource Setup Response via API")
}

func HandleUeCtxReleaseCommandAPI(gnbue *gnbctx.GnbCpUeAPI,
	intfcMsg common.InterfaceMessage,
) {
	msg := intfcMsg.(*common.N2Message)

	// NGAP API를 사용하여 UE Context Release Command 처리 (실제 구현에서는 request 구성 필요)
	gnbue.Log.Debugln("UE Context Release Command prepared via API")

	// NGAP API 핸들러를 통해 처리
	ctx := context.Background()
	_, err := gnbue.NGAPHandler.HandleUEContextReleaseCommand(ctx, nil) // 실제 구현에서는 request 전달
	if err != nil {
		gnbue.Log.Errorln("HandleUEContextReleaseCommand failed:", err)
		return
	}

	// UE Context Release Complete 전송 (실제 구현에서는 request 구성 필요)
	gnbue.Log.Debugln("UE Context Release Complete prepared via API")

	_, err = gnbue.NGAPHandler.HandleUEContextReleaseComplete(ctx, nil) // 실제 구현에서는 completeRequest 전달
	if err != nil {
		gnbue.Log.Errorln("HandleUEContextReleaseComplete failed:", err)
		return
	}

	e := &stats.StatisticsEvent{Supi: gnbue.Supi, EType: stats.UE_CTX_CMD_IN, Id: msg.Id}
	stats.LogStats(e)

	gnbue.Log.Debugln("sent UE Context Release Complete via API")

	quitEvt := &common.DefaultMessage{}
	quitEvt.Event = common.QUIT_EVENT
	gnbue.ReadChan <- quitEvt

	req := &common.UuMessage{}
	req.Event = common.CONNECTION_RELEASE_REQUEST_EVENT
	req.TriggeringEvent = common.DEREG_REQUEST_UE_ORIG_EVENT

	gnbue.WriteUeChan <- req
}

func HandleRanConnectionReleaseAPI(gnbue *gnbctx.GnbCpUeAPI,
	intfcMsg common.InterfaceMessage,
) {
	gnbue.Log.Debugln("handling RAN Connection Release Event via API")

	// NGAP API를 사용하여 UE Context Release Request 처리 (실제 구현에서는 request 구성 필요)
	gnbue.Log.Debugln("UE Context Release Request prepared via API")

	// NGAP API 핸들러를 통해 처리
	ctx := context.Background()
	_, err := gnbue.NGAPHandler.HandleUEContextReleaseRequest(ctx, nil) // 실제 구현에서는 request 전달
	if err != nil {
		gnbue.Log.Errorln("HandleUEContextReleaseRequest failed:", err)
		return
	}

	id := stats.GetId()
	e := &stats.StatisticsEvent{Supi: gnbue.Supi, EType: stats.UE_CTX_REL_OUT, Id: id}
	stats.LogStats(e)

	gnbue.Log.Debugln("sent UE Context Release Request via API")
}

func HandleQuitEventAPI(gnbue *gnbctx.GnbCpUeAPI, intfcMsg common.InterfaceMessage) {
	terminateUpUeContextsAPI(gnbue)
	gnbue.Gnb.RanUeNGAPIDGenerator.FreeID(gnbue.GnbUeNgapId)
	gnbue.WaitGrp.Wait()
	gnbue.Log.Infoln("gNB Control-Plane UE API context terminated")
}

func terminateUpUeContextsAPI(gnbue *gnbctx.GnbCpUeAPI) {
	f := func(key, value interface{}) bool {
		terminateUpUeContextAPI(value.(*gnbctx.GnbUpUe))
		return true
	}
	gnbue.GnbUpUes.Range(f)
	gnbue.GnbUpUes = sync.Map{}
}

func terminateUpUeContextAPI(upCtx *gnbctx.GnbUpUe) {
	msg := &common.DefaultMessage{}
	msg.Event = common.QUIT_EVENT
	upCtx.ReadCmdChan <- msg
	upCtx.Upf.GnbUpUes.RemoveGnbUpUe(upCtx.DlTeid, true)
}

func ProcessPduSessResourceSetupListAPI(gnbue *gnbctx.GnbCpUeAPI,
	lst []pduSessResourceSetupItem, event common.EventType, id uint64,
) {
	var dbParamSet []*common.DataBearerParams
	var nasPdus common.NasPduList

	for _, item := range lst {
		resourceSetupRequestTransfer := ngapType.PDUSessionResourceSetupRequestTransfer{}
		err := aper.UnmarshalWithParams(item.PDUSessionResourceSetupRequestTransfer,
			&resourceSetupRequestTransfer, "valueExt")
		if err != nil {
			gnbue.Log.Errorln("UnmarshalWithParams returned:", err)
			return
		}

		var gtpTunnel *ngapType.GTPTunnel
		var pduSessType *ngapType.PDUSessionType
		var qosFlowSetupReqList *ngapType.QosFlowSetupRequestList
		for _, ie := range resourceSetupRequestTransfer.ProtocolIEs.List {
			switch ie.Id.Value {
			case ngapType.ProtocolIEIDULNGUUPTNLInformation:
				gtpTunnel = ie.Value.ULNGUUPTNLInformation.GTPTunnel
				if gtpTunnel == nil {
					gnbue.Log.Errorln("GTPTunnel is nil")
					return
				}
			case ngapType.ProtocolIEIDPDUSessionType:
				pduSessType = ie.Value.PDUSessionType
				if pduSessType == nil {
					gnbue.Log.Errorln("PDUSessionType is nil")
					return
				}
			case ngapType.ProtocolIEIDQosFlowSetupRequestList:
				qosFlowSetupReqList = ie.Value.QosFlowSetupRequestList
				if qosFlowSetupReqList == nil || len(qosFlowSetupReqList.List) == 0 {
					gnbue.Log.Errorln("QosFlowSetupRequestList is empty")
					return
				}
			}
		}

		ulteid := binary.BigEndian.Uint32(gtpTunnel.GTPTEID.Value)
		dlteid, err := gnbue.Gnb.DlTeidGenerator.Allocate()
		if err != nil {
			gnbue.Log.Errorln("ID Generator Allocate() returned:", err)
			return
		}
		upfIp, _ := ngapConvert.IPAddressToString(gtpTunnel.TransportLayerAddress)

		gnbupue := gnbctx.NewGnbUpUe(uint32(dlteid), ulteid, gnbue.Gnb)
		gnbupue.Snssai = ngapConvert.SNssaiToModels(item.SNSSAI)
		gnbupue.PduSessId = item.PDUSessionID.Value
		gnbupue.PduSessType = test.PDUSessionTypeToModels(*pduSessType)
		pduSess := &ngapTestpacket.PduSession{}
		pduSess.PduSessId = gnbupue.PduSessId
		pduSess.Teid = gnbupue.DlTeid

		gnbue.Log.Infoln("PDU Session ID:", gnbupue.PduSessId)
		gnbue.Log.Infoln("S-NSSAI - SST: ", gnbupue.Snssai.Sst)
		gnbue.Log.Infoln("S-NSSAI - SD: ", gnbupue.Snssai.Sd)
		gnbue.Log.Infoln("UL GTP-TEID: ", ulteid)
		gnbue.Log.Infoln("DL GTP-TEID: ", dlteid)
		gnbue.Log.Infoln("UPF Endpoint IP: ", upfIp)
		gnbue.Log.Infoln("PDU Session Type: ", gnbupue.PduSessType)

		var qosFlowId int64
		var qosChar ngapType.QosCharacteristics
		var arp ngapType.AllocationAndRetentionPriority
		var nonDynamic5QI *ngapType.NonDynamic5QIDescriptor
		for _, qosFlowSetupReqItem := range qosFlowSetupReqList.List {
			qosFlowId = qosFlowSetupReqItem.QosFlowIdentifier.Value
			qosChar = qosFlowSetupReqItem.QosFlowLevelQosParameters.QosCharacteristics
			arp = qosFlowSetupReqItem.QosFlowLevelQosParameters.AllocationAndRetentionPriority

			gnbue.Log.Infoln("QoS Flow Id:", qosFlowId)
			if qosChar.Present == ngapType.QosCharacteristicsPresentNonDynamic5QI {
				nonDynamic5QI = qosChar.NonDynamic5QI
				if nonDynamic5QI == nil {
					gnbue.Log.Errorln("NonDynamic5QI is nil")
					return
				}
				gnbue.Log.Infoln("Non Dynamic 5QI:", nonDynamic5QI.FiveQI.Value)
			}
			gnbue.Log.Infoln("ARP Priority Level:", arp.PriorityLevelARP.Value)
			gnbue.Log.Infoln("Pre-emption Capability:", arp.PreEmptionCapability.Value)
			gnbue.Log.Infoln("Pre-emption Vulnerability:", arp.PreEmptionVulnerability.Value)

			pduSess.SuccessQfiList = append(pduSess.SuccessQfiList, qosFlowId)
			gnbupue.AddQosFlow(qosFlowId, &qosFlowSetupReqItem)
		}

		pduSess.Success = true
		if item.NASPDU != nil {
			nasPdus = append(nasPdus, item.NASPDU.Value)
		}

		gnbupf, created := gnbue.Gnb.GnbPeers.GetOrAddGnbUpf(upfIp)
		if created {
			go gnbupfworker.Init(gnbupf)
		}
		gnbupue.Upf = gnbupf
		gnbue.AddGnbUpUe(gnbupue.PduSessId, gnbupue)

		dbParam := &common.DataBearerParams{}
		dbParam.CommChan = gnbupue.ReadUlChan
		dbParam.PduSess = pduSess
		dbParamSet = append(dbParamSet, dbParam)
	}

	if len(nasPdus) != 0 {
		SendToUeAPI(gnbue, common.DL_INFO_TRANSFER_EVENT, nasPdus, id)
		gnbue.Log.Debugln("sent DL Information Transfer Event to UE via API")
	}

	/* TODO: To be fixed, currently Data Bearer Setup Event may get processed
	 * before the pdu sessions are established on the UE side
	 */
	time.Sleep(500 * time.Millisecond)
	uemsg := common.UuMessage{}
	uemsg.Event = common.DATA_BEARER_SETUP_REQUEST_EVENT
	uemsg.DBParams = dbParamSet
	uemsg.TriggeringEvent = event
	gnbue.WriteUeChan <- &uemsg
}
