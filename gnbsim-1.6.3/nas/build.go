package nas

import (
	"bytes"
	"fmt"

	realuectx "github.com/omec-project/gnbsim/realue/context"
	"github.com/omec-project/nas"
	"github.com/omec-project/nas/nasConvert"
	"github.com/omec-project/nas/nasMessage"
	"github.com/omec-project/nas/nasTestpacket"
	"github.com/omec-project/nas/nasType"
	"github.com/omec-project/openapi/models"
)

// GetServiceRequest creates a Service Request NAS message
func GetServiceRequest(ue *realuectx.RealUe) ([]byte, error) {
	nasMsg := BuildServiceRequest(nasMessage.ServiceTypeData)
	serviceRequest := nasMsg.ServiceRequest

	guti := nasConvert.GutiToNas(ue.Guti)
	serviceRequest.SetTypeOfIdentity(nasMessage.MobileIdentity5GSType5gSTmsi)
	serviceRequest.SetAMFSetID(guti.GetAMFSetID())
	serviceRequest.SetAMFPointer(guti.GetAMFPointer())
	serviceRequest.SetTMSI5G(guti.GetTMSI5G())
	serviceRequest.SetNasKeySetIdentifiler(uint8(ue.NgKsi.Ksi))

	data := new(bytes.Buffer)
	err := nasMsg.GmmMessageEncode(data)
	if err != nil {
		return nil, fmt.Errorf("encode failed:+%v", err)
	}

	return data.Bytes(), nil
}

// BuildServiceRequest creates a Service Request message template
func BuildServiceRequest(serviceType uint8) *nas.Message {
	m := nas.NewMessage()
	m.GmmMessage = nas.NewGmmMessage()
	m.GmmHeader.SetMessageType(nas.MsgTypeServiceRequest)

	serviceRequest := nasMessage.NewServiceRequest(0)
	serviceRequest.SetExtendedProtocolDiscriminator(nasMessage.Epd5GSMobilityManagementMessage)
	serviceRequest.SetSecurityHeaderType(nas.SecurityHeaderTypePlainNas)
	serviceRequest.SetMessageType(nas.MsgTypeServiceRequest)
	serviceRequest.SetServiceTypeValue(serviceType)
	serviceRequest.SetNasKeySetIdentifiler(0x01)
	serviceRequest.SetAMFSetID(uint16(0xFE) << 2)
	serviceRequest.SetAMFPointer(0)
	serviceRequest.SetTMSI5G([4]uint8{0, 0, 0, 1})
	serviceRequest.TMSI5GS.SetLen(7)
	switch serviceType {
	case nasMessage.ServiceTypeMobileTerminatedServices:
		serviceRequest.AllowedPDUSessionStatus = new(nasType.AllowedPDUSessionStatus)
		serviceRequest.AllowedPDUSessionStatus.SetIei(nasMessage.ServiceRequestAllowedPDUSessionStatusType)
		serviceRequest.AllowedPDUSessionStatus.SetLen(2)
		serviceRequest.AllowedPDUSessionStatus.Buffer = []uint8{0x00, 0x08}
	case nasMessage.ServiceTypeData:
		serviceRequest.UplinkDataStatus = new(nasType.UplinkDataStatus)
		serviceRequest.UplinkDataStatus.SetIei(nasMessage.ServiceRequestUplinkDataStatusType)
		serviceRequest.UplinkDataStatus.SetLen(2)
		serviceRequest.UplinkDataStatus.Buffer = []uint8{0x00, 0x04}
	case nasMessage.ServiceTypeSignalling:
	}

	m.ServiceRequest = serviceRequest
	return m
}

// GetRegistrationRequest creates a Registration Request NAS message
func GetRegistrationRequest(ue *realuectx.RealUe, registrationType uint8, mobileIdentity nasType.MobileIdentity5GS,
	requestedNSSAI *nasType.RequestedNSSAI, ueSecurityCapability *nasType.UESecurityCapability,
	capability5GMM *nasType.Capability5GMM, nasMessageContainer []uint8,
	uplinkDataStatus *nasType.UplinkDataStatus) []byte {
	return nasTestpacket.GetRegistrationRequest(registrationType, mobileIdentity, requestedNSSAI,
		ueSecurityCapability, capability5GMM, nasMessageContainer, uplinkDataStatus)
}

// GetAuthenticationResponse creates an Authentication Response NAS message
func GetAuthenticationResponse(resStat []byte, eapMessage string) []byte {
	return nasTestpacket.GetAuthenticationResponse(resStat, eapMessage)
}

// GetSecurityModeComplete creates a Security Mode Complete NAS message
func GetSecurityModeComplete(registrationRequestWith5GMM []byte) []byte {
	return nasTestpacket.GetSecurityModeComplete(registrationRequestWith5GMM)
}

// GetRegistrationComplete creates a Registration Complete NAS message
func GetRegistrationComplete(sorTransparentContainer []uint8) []byte {
	return nasTestpacket.GetRegistrationComplete(sorTransparentContainer)
}

// GetDeregistrationRequest creates a Deregistration Request NAS message
func GetDeregistrationRequest(accessType uint8, switchOff uint8, ngKsi uint8, mobileIdentity5GS nasType.MobileIdentity5GS) []byte {
	return nasTestpacket.GetDeregistrationRequest(accessType, switchOff, ngKsi, mobileIdentity5GS)
}

// GetUlNasTransport creates an UL NAS Transport message
func GetUlNasTransport(pduSessionId uint8, requestType uint8, dnn string, sNssai *models.Snssai) []byte {
	return nasTestpacket.GetUlNasTransport_PduSessionEstablishmentRequest(pduSessionId, requestType, dnn, sNssai)
}
