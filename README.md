# 5G Core Network Project

이 프로젝트는 5G Core Network 구현을 위한 Free5GC와 gNBSim을 포함한 개발 환경입니다.

## 프로젝트 구성

### Free5GC
- 3GPP 5G Core Network의 오픈소스 구현체
- AMF, SMF, UPF, UDM, UDR 등 5G Core Network Functions 포함
- Docker 컨테이너 기반 배포 지원

### gNBSim
- 5G gNodeB 시뮬레이터
- UE(User Equipment) 시뮬레이션 기능
- 5G 네트워크 테스트 및 검증 도구

## 시작하기

### 사전 요구사항
- Docker 및 Docker Compose
- Go 1.19 이상
- Make

### 설치 및 실행

1. Free5GC 실행:
```bash
cd free5gc
make all
```

2. gNBSim 실행:
```bash
cd gnbsim-1.6.3
./gnbsim
```

## 라이선스

- Free5GC: Apache 2.0 License
- gNBSim: Apache 2.0 License

## 기여하기

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 문의

프로젝트에 대한 문의사항이 있으시면 이슈를 생성해 주세요.
