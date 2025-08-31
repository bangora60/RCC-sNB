# NGAP API Package

이 패키지는 AMF와 gNB 간의 NGAP 프로토콜을 Elementary Procedure 기반의 내부 함수 호출 형태로 구현한 API입니다.

## 개요

기존의 NGAP 프로토콜 메시지 기반 통신을 함수 호출 형태로 변경하여 다음과 같은 장점을 제공합니다:

- **단순화된 통신**: 복잡한 프로토콜 메시지 대신 직접적인 함수 호출
- **타입 안전성**: Go의 강력한 타입 시스템 활용
- **디버깅 용이성**: 함수 호출 스택 추적 가능
- **테스트 용이성**: 단위 테스트 작성이 쉬움
- **성능 향상**: 프로토콜 오버헤드 제거

## 구조

```
ngap_api/
├── types.go      # 타입 정의 및 인터페이스
├── handler.go    # 핸들러 구현
├── example.go    # 사용 예제
└── README.md     # 이 파일
```

## 주요 컴포넌트

### 1. NGAPHandler 인터페이스

모든 NGAP 절차를 처리하는 메인 인터페이스입니다.

```go
type NGAPHandler interface {
    HandleNGSetup(ctx context.Context, request *NGSetupRequest) (*NGSetupResponse, error)
    HandleInitialUEMessage(ctx context.Context, request *InitialUEMessageRequest) (*InitialUEMessageResponse, error)
    // ... 기타 메서드들
}
```

### 2. AMFHandler 인터페이스

AMF 측에서 처리할 절차들을 정의합니다.

```go
type AMFHandler interface {
    ProcessNGSetup(request *NGSetupRequest) (*NGSetupResponse, error)
    ProcessInitialUEMessage(request *InitialUEMessageRequest) (*InitialUEMessageResponse, error)
    // ... 기타 메서드들
}
```

### 3. GNBHandler 인터페이스

gNB 측에서 처리할 절차들을 정의합니다.

```go
type GNBHandler interface {
    ProcessNGSetup(request *NGSetupRequest) (*NGSetupResponse, error)
    ProcessInitialUEMessage(request *InitialUEMessageRequest) (*InitialUEMessageResponse, error)
    // ... 기타 메서드들
}
```

## 지원하는 NGAP 절차

### NG Setup 절차 (비활성화 - 내부 함수 호출에서는 불필요)
- `HandleNGSetup`: NG Setup Request/Response 처리 (비활성화)
- `HandleNGReset`: NG Reset/ResetAcknowledge 처리 (비활성화)

### UE Context 절차
- `HandleInitialUEMessage`: Initial UE Message 처리
- `HandleDownlinkNASTransport`: Downlink NAS Transport 처리
- `HandleUplinkNASTransport`: Uplink NAS Transport 처리
- `HandleInitialContextSetup`: Initial Context Setup Request/Response 처리
- `HandleUEContextReleaseRequest`: UE Context Release Request 처리
- `HandleUEContextReleaseCommand`: UE Context Release Command 처리
- `HandleUEContextReleaseComplete`: UE Context Release Complete 처리
- `HandleUEContextModificationRequest`: UE Context Modification Request/Response 처리

### PDU Session 절차
- `HandlePDUSessionResourceSetup`: PDU Session Resource Setup 처리
- `HandlePDUSessionResourceRelease`: PDU Session Resource Release 처리
- `HandlePDUSessionResourceModify`: PDU Session Resource Modify 처리
- `HandlePDUSessionResourceModifyIndication`: PDU Session Resource Modify Indication 처리
- `HandlePDUSessionResourceNotify`: PDU Session Resource Notify 처리

### Handover 절차
- `HandleHandoverRequired`: Handover Required 처리
- `HandleHandoverRequest`: Handover Request/RequestAcknowledge 처리
- `HandleHandoverFailure`: Handover Failure 처리
- `HandleHandoverNotify`: Handover Notify 처리
- `HandleHandoverCancel`: Handover Cancel/CancelAcknowledge 처리

### Path Switch 절차
- `HandlePathSwitchRequest`: Path Switch Request/RequestAcknowledge/RequestFailure 처리

### RRC 절차
- `HandleUERadioCapabilityCheckRequest`: UE Radio Capability Check Request/Response 처리
- `HandleUERadioCapabilityInfoIndication`: UE Radio Capability Info Indication 처리
- `HandleRRCInactiveTransitionReport`: RRC Inactive Transition Report 처리

### Location 절차
- `HandleLocationReport`: Location Report 처리
- `HandleLocationReportingFailureIndication`: Location Reporting Failure Indication 처리

### Configuration 절차
- `HandleRANConfigurationUpdate`: RAN Configuration Update/Acknowledge/Failure 처리
- `HandleAMFConfigurationUpdate`: AMF Configuration Update/Acknowledge/Failure 처리

### Transport 절차
- `HandleUplinkRANStatusTransfer`: Uplink RAN Status Transfer 처리
- `HandleUplinkRANConfigurationTransfer`: Uplink RAN Configuration Transfer 처리
- `HandleUplinkUEAssociatedNRPPaTransport`: Uplink UE Associated NRPPa Transport 처리
- `HandleUplinkNonUEAssociatedNRPPaTransport`: Uplink Non-UE Associated NRPPa Transport 처리
- `HandleDownlinkUEAssociatedNRPPaTransport`: Downlink UE Associated NRPPa Transport 처리
- `HandleDownlinkNonUEAssociatedNRPPaTransport`: Downlink Non-UE Associated NRPPa Transport 처리

### Paging 절차
- `HandlePaging`: Paging 처리

### Overload 절차
- `HandleOverloadStart`: Overload Start 처리
- `HandleOverloadStop`: Overload Stop 처리

### Trace 절차
- `HandleDeactivateTrace`: Deactivate Trace 처리
- `HandleTraceStart`: Trace Start 처리
- `HandleTraceFailureIndication`: Trace Failure Indication 처리

### PWS (Public Warning System) 절차
- `HandleWriteReplaceWarningRequest`: Write Replace Warning Request/Response 처리
- `HandlePWSFailureIndication`: PWS Failure Indication 처리
- `HandlePWSRestartIndication`: PWS Restart Indication 처리

### AMF Status 절차
- `HandleAMFStatusIndication`: AMF Status Indication 처리

### UE TNLA Binding 절차
- `HandleUETNLABindingReleaseRequest`: UE TNLA Binding Release Request 처리

### Reroute NAS 절차
- `HandleRerouteNASRequest`: Reroute NAS Request 처리

### Secondary RAT Data Usage 절차
- `HandleSecondaryRATDataUsageReport`: Secondary RAT Data Usage Report 처리

### Private Message 절차
- `HandlePrivateMessage`: Private Message 처리

### 기타 절차
- `HandleNASNonDeliveryIndication`: NAS Non-Delivery Indication 처리
- `HandleErrorIndication`: Error Indication 처리
- `HandleCellTrafficTrace`: Cell Traffic Trace 처리

## 사용 방법

### 1. 핸들러 생성

```go
// AMF 핸들러 생성
amfHandler := &YourAMFHandler{}

// gNB 핸들러 생성
gnbHandler := &YourGNBHandler{}

// NGAP 핸들러 생성
ngapHandler := NewNGAPHandler(amfHandler, gnbHandler)
```

### 2. 요청 처리

```go
// NG Setup 요청 생성
request := &NGSetupRequest{
    GlobalRANNodeID: &ngapType.GlobalRANNodeID{...},
    RANNodeName: &ngapType.RANNodeName{...},
    // ... 기타 필드들
}

// 요청 처리
ctx := context.Background()
response, err := ngapHandler.HandleNGSetup(ctx, request)
if err != nil {
    log.Printf("Error: %v", err)
    return
}

// 응답 처리
log.Printf("AMF Name: %s", response.AMFName.Value)
```

### 3. 커스텀 핸들러 구현

```go
type CustomAMFHandler struct {
    // 필요한 필드들
}

func (h *CustomAMFHandler) ProcessNGSetup(request *NGSetupRequest) (*NGSetupResponse, error) {
    // 커스텀 로직 구현
    log.Printf("Processing NG Setup Request")
    
    // 응답 생성
    response := &NGSetupResponse{
        AMFName: &ngapType.AMFName{Value: "CustomAMF"},
        // ... 기타 필드들
    }
    
    return response, nil
}

// 나머지 메서드들도 구현...
```

## 에러 처리

패키지는 다음과 같은 에러 코드를 제공합니다:

```go
const (
    ErrorCodeInvalidRequest = 1001
    ErrorCodeTimeout        = 1002
    ErrorCodeConnectionFailed = 1003
    ErrorCodeInternalError  = 1004
)
```

에러는 `NGAPError` 타입으로 반환됩니다:

```go
type NGAPError struct {
    Code    int
    Message string
}
```

## 마이그레이션 가이드

### 기존 NGAP 프로토콜에서 마이그레이션

1. **기존 NGAP 메시지 처리 코드를 함수로 변환**
2. **AMFHandler 또는 GNBHandler 인터페이스 구현**
3. **NGAPHandler를 사용하여 요청 처리**
4. **기존 프로토콜 스택 제거**

### 예제

```go
// 기존 방식 (NGAP 메시지)
func handleNGSetupMessage(message *ngapType.NGSetupRequest) {
    // 복잡한 메시지 파싱 및 처리
}

// 새로운 방식 (함수 호출)
func (h *CustomHandler) ProcessNGSetup(request *NGSetupRequest) (*NGSetupResponse, error) {
    // 직접적인 구조체 접근
    return response, nil
}
```

## 테스트

각 핸들러는 독립적으로 테스트할 수 있습니다:

```go
func TestNGSetup(t *testing.T) {
    handler := &TestAMFHandler{}
    
    request := &NGSetupRequest{...}
    response, err := handler.ProcessNGSetup(request)
    
    assert.NoError(t, err)
    assert.NotNil(t, response)
    // ... 추가 검증
}
```

## 성능 고려사항

- **메모리 사용량**: 프로토콜 메시지 직렬화/역직렬화 오버헤드 제거
- **CPU 사용량**: 함수 호출로 인한 성능 향상
- **네트워크 오버헤드**: 내부 함수 호출로 네트워크 지연 제거

## 확장성

새로운 NGAP 절차를 추가하려면:

1. `types.go`에 새로운 요청/응답 구조체 추가
2. `NGAPHandler` 인터페이스에 새로운 메서드 추가
3. `AMFHandler`와 `GNBHandler` 인터페이스에 새로운 메서드 추가
4. `handler.go`에 구현 추가
5. `example.go`에 사용 예제 추가

## 라이선스

이 패키지는 gnbsim 프로젝트의 일부로 동일한 라이선스를 따릅니다.
