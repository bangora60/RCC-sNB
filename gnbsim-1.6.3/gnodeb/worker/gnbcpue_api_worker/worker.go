// SPDX-FileCopyrightText: 2021 Open Networking Foundation <info@opennetworking.org>
//
// SPDX-License-Identifier: Apache-2.0

package gnbcpue_api_worker

import (
	"github.com/omec-project/gnbsim/common"
	gnbctx "github.com/omec-project/gnbsim/gnodeb/context"
)

func Init(gnbue *gnbctx.GnbCpUeAPI) {
	err := HandleEvents(gnbue)
	if err != nil {
		gnbue.Log.Infoln("failed to handle event", err)
	}
}

func HandleEvents(gnbue *gnbctx.GnbCpUeAPI) (err error) {
	for msg := range gnbue.ReadChan {
		evt := msg.GetEventType()
		gnbue.Log.Infoln("Handling event:", evt)

		switch msg.GetEventType() {
		case common.CONNECTION_REQUEST_EVENT:
			HandleConnectRequest(gnbue, msg)
		case common.REG_REQUEST_EVENT, common.SERVICE_REQUEST_EVENT:
			HandleInitialUEMessageAPI(gnbue, msg)
		case common.UL_INFO_TRANSFER_EVENT:
			HandleUlInfoTransferAPI(gnbue, msg)
		case common.DATA_BEARER_SETUP_RESPONSE_EVENT:
			HandleDataBearerSetupResponseAPI(gnbue, msg)
		case common.DOWNLINK_NAS_TRANSPORT_EVENT:
			HandleDownlinkNasTransportAPI(gnbue, msg)
		case common.INITIAL_CTX_SETUP_REQUEST_EVENT:
			HandleInitialContextSetupRequestAPI(gnbue, msg)
		case common.PDU_SESS_RESOURCE_SETUP_REQUEST_EVENT:
			HandlePduSessResourceSetupRequestAPI(gnbue, msg)
		case common.PDU_SESS_RESOURCE_RELEASE_COMMAND_EVENT:
			HandlePduSessResourceReleaseCommandAPI(gnbue, msg)
		case common.UE_CTX_RELEASE_COMMAND_EVENT:
			HandleUeCtxReleaseCommandAPI(gnbue, msg)
		case common.TRIGGER_AN_RELEASE_EVENT:
			HandleRanConnectionReleaseAPI(gnbue, msg)
		case common.QUIT_EVENT:
			HandleQuitEventAPI(gnbue, msg)
		default:
			gnbue.Log.Infoln("event", evt, "is not supported")
		}

		// TODO: Need to return and handle errors from handlers
	}
	return nil
}

func SendToUeAPI(gnbue *gnbctx.GnbCpUeAPI, event common.EventType, nasPdus common.NasPduList, id uint64) {
	gnbue.Log.Debugln("sending event", event, "to SimUe via API. Id:", id)
	uemsg := common.UuMessage{}
	uemsg.Id = id
	uemsg.Event = event
	uemsg.NasPdus = nasPdus
	gnbue.WriteUeChan <- &uemsg
}
