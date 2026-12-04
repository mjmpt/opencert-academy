---
id: saa-l-3.1b
exam: saa-c03
lang: ko
title: "S3 성능, 하이브리드 스토리지 및 데이터 이동: Storage Gateway, DataSync 및 Transfer Family"
summary: "Amazon S3에서 최상의 성능을 끌어내고 AWS Storage Gateway, DataSync 및 Transfer Family로 온프레미스 환경을 연결합니다."
---

## 시나리오

한 영화 스튜디오는 원본 영상을 온프레미스에 보관하고 렌더링은 AWS에서 실행합니다. 편집자들은 클라우드 스토리지가 뒷받침하는 로컬 공유 폴더에서 파일을 열어야 하고, 다른 대륙에 있는 원격 촬영팀의 업로드는 느리며, 파트너사는 스튜디오가 더 이상 패치하고 싶지 않은 서버로 SFTP를 통해 매일 배치 파일을 전송합니다. 또한 향후 몇 달 동안 10 PB의 아카이브 영상을 S3로 옮겨야 합니다. 각 흐름에 맞는 서비스를 선택해야 합니다.

## 알아야 할 핵심 내용

### S3의 확장 방식

Amazon S3는 버킷에 객체(개당 최대 5 TB)를 저장합니다. S3는 객체 이름 앞부분인 **접두사(prefix)** 단위로 요청 속도를 확장합니다. 애플리케이션은 접두사당 초당 수천 건의 요청을 처리할 수 있고 여러 접두사에 분산하여 전체 처리량을 높일 수 있으므로, 접두사가 많은 데이터 레이크는 매우 높은 집계 처리량에 도달할 수 있습니다. S3는 쓰기 후 읽기 및 목록 조회에 대해 강력한 일관성(strong consistency)을 제공합니다. 성능을 위해 더 이상 무작위 키 접두사를 사용할 필요는 없지만, 날짜나 테넌트별로 합리적으로 분할하면 여전히 병렬 액세스에 도움이 됩니다.

성능 향상 기법은 다음과 같습니다.

- **멀티파트 업로드(Multipart upload)**: 대용량 객체(100 MB 이상 권장, 5 GB 이상 필수)를 분할하여 파트를 병렬로 업로드하고 실패한 파트만 재시도합니다.
- **바이트 범위 가져오기(Byte-range fetches)**: 객체의 일부를 병렬로 다운로드하거나 필요한 헤더 부분만 다운로드합니다.
- **S3 Transfer Acceleration**: 가장 가까운 CloudFront 엣지 로케이션을 거쳐 AWS 백본을 통해 업로드를 라우팅하므로 버킷으로의 장거리 전송 속도를 높입니다. 요금이 부과되며 버킷별로 활성화합니다.
- **병렬 처리 및 AWS CRT 기반 클라이언트**: 여러 연결을 사용하여 네트워크 대역폭을 최대한 활용합니다.
- **S3 Select 및 Athena**: 객체에서 필요한 데이터만 검색합니다.
- **CloudFront**: 읽기 요청자 가까운 곳에 객체를 캐시합니다.
- **S3 Express One Zone**: 디렉터리 버킷을 사용하여 한 자릿수 밀리초 액세스로 지연 시간에 민감한 워크로드를 처리하는 고성능 단일 AZ 클래스입니다.
- **Mountpoint for Amazon S3**: Linux의 읽기 집약적 워크로드를 위해 버킷을 로컬 파일 시스템처럼 표시합니다.

### AWS Storage Gateway를 활용한 하이브리드 스토리지

Storage Gateway는 로컬 어플라이언스(가상 머신, 하드웨어 어플라이언스) 또는 EC2를 통해 온프레미스 애플리케이션을 클라우드 스토리지에 연결합니다. 게이트웨이 유형은 다음과 같습니다.

| 게이트웨이 | 제공 형태 | 백엔드 스토리지 | 용도 |
|---|---|---|---|
| S3 File Gateway | NFS 또는 SMB 공유 | S3 객체(로컬 캐시 포함) | 파일 공유, 백업, 데이터 레이크 수집 |
| Volume Gateway | iSCSI 볼륨 | S3에 저장되는 EBS 스냅샷을 사용하는 캐시형 또는 저장형 볼륨 | 블록 스토리지 백업, 재해 복구 |
| Tape Gateway | 가상 테이프 라이브러리 | S3 및 Glacier | 물리적 테이프 백업 대체 |

로컬 캐싱은 최근 사용한 데이터를 온프레미스에 유지하여 짧은 지연 시간을 제공합니다. 애플리케이션이 온프레미스에서 계속 실행되면서 AWS 스토리지에 지속적으로 연결해야 할 때 Storage Gateway를 사용하십시오.

### AWS DataSync

DataSync는 온프레미스 스토리지(NFS, SMB, HDFS, 객체 스토어), 다른 클라우드 및 AWS 스토리지(S3, EFS, FSx) 간에 대용량 데이터를 이동하는 관리형 데이터 전송 서비스입니다. 소스의 소프트웨어 **에이전트**가 데이터를 읽으면 DataSync가 예약, 병렬 처리, 전송 중 암호화, 무결성 검사 및 대역폭 제한을 처리합니다. 임시 복사 도구보다 빠르며 일회성 마이그레이션과 반복 복제 모두에 적합합니다. AWS 스토리지 서비스 간 전송에도 사용할 수 있습니다.

### AWS Transfer Family

Transfer Family는 S3 또는 EFS에 데이터를 저장하는 관리형 **SFTP, FTPS, FTP 및 AS2** 엔드포인트를 제공합니다. 파트너사는 기존 클라이언트를 그대로 사용하고 스튜디오는 서버를 제거할 수 있습니다. 인증은 서비스 관리형 사용자, Active Directory 또는 API Gateway와 Lambda를 통한 사용자 지정 자격 증명 공급자를 사용할 수 있습니다. VPC 엔드포인트와 탄력적 IP를 통한 고정 IP 주소를 지원합니다.

### AWS Snow Family

매우 큰 데이터 세트나 네트워크 연결이 열악한 경우 AWS Snowball Edge 디바이스를 배송받아 데이터를 로드한 뒤 반송합니다. 결정은 계산을 통해 내립니다. 데이터 세트 크기와 사용 가능한 대역폭을 비교하십시오. 1 Gbps 링크로 10 PB를 옮기면 수년이 걸리는 반면, Snowball Edge 디바이스나 Direct Connect 링크를 사용하면 몇 달 안에 완료할 수 있습니다.

### 선택 기준

| 요구 사항 | 서비스 |
|---|---|
| 캐시를 갖춘 클라우드 스토리지 기반 로컬 공유 | Storage Gateway(S3 File Gateway) |
| S3, EFS 또는 FSx로의 일회성 또는 예약 대량 복사 | DataSync |
| SFTP 또는 FTP를 사용하는 파트너사 | Transfer Family |
| 네트워크가 약한 환경의 페타바이트급 데이터 | Snowball Edge |
| 단일 버킷으로의 빠른 장거리 업로드 | S3 Transfer Acceleration |
| 낮은 지연 시간의 실시간 애플리케이션 액세스 | S3 Express One Zone 또는 EBS 또는 FSx |

## 실무 작동 방식

스튜디오를 위한 구성 절차는 다음과 같습니다.

1. 온프레미스에 2 TB 캐시 디스크를 갖춘 S3 File Gateway VM을 배포합니다. 편집자는 SMB 공유를 마운트합니다. 파일은 렌더링 팜이 사용할 수 있도록 S3에 객체로 나타납니다.
2. 업로드 버킷에 Transfer Acceleration을 활성화하고 원격 촬영팀이 멀티파트 업로드와 함께 가속 엔드포인트를 사용하도록 합니다.
3. 파트너사를 위해 VPC 엔드포인트, 탄력적 IP 및 S3 폴더에 매핑된 서비스 관리형 사용자를 갖춘 Transfer Family SFTP 서버를 생성합니다.
4. 처음 6 PB는 Snowball Edge 디바이스를 주문해 옮기고, 나머지 데이터와 지속적인 변경분은 Direct Connect를 통한 DataSync로 전송합니다.

```bash
aws s3 cp footage.mov s3://studio-uploads/ --endpoint-url https://studio-uploads.s3-accelerate.amazonaws.com
aws datasync create-task --source-location-arn arn:aws:datasync:eu-west-1:111122223333:location/loc-0src \
  --destination-location-arn arn:aws:datasync:eu-west-1:111122223333:location/loc-0dst \
  --name archive-to-s3 --options VerifyMode=ONLY_FILES_TRANSFERRED,BytesPerSecond=-1
```

디바이스를 주문하기 전에 계산해 봅니다. 유효 속도 800 Mbps에서 10 PB는 약 10 x 10^15 x 8비트를 초당 8 x 10^8비트로 나눈 값으로, 대략 1 x 10^8초 즉 3년 이상이 걸립니다. 이것이 대량 데이터에 물리적 전송을 선택하는 이유입니다.

## 흔한 실수

- **대용량 파일을 단일 스레드로 업로드하는 것.** 멀티파트 업로드와 병렬 처리를 사용하십시오.
- **동일 리전의 클라이언트에 Transfer Acceleration을 활성화하는 것.** 장거리 전송에만 도움이 되며 추가 비용이 발생합니다.
- **일회성 마이그레이션에 Storage Gateway를 사용하는 것.** 마이그레이션에는 DataSync 또는 Snowball을 사용하십시오.
- **S3를 POSIX 잠금이 있는 파일 시스템처럼 취급하는 것.** 필요한 경우 EFS 또는 FSx를 사용하십시오.
- **자체 관리형 SFTP 서버를 운영하는 것.** Transfer Family를 사용하면 패치 작업이 사라지고 자동으로 확장됩니다.
- **네트워크 계산을 무시하는 것.** 데이터 세트 크기를 실제 대역폭으로 나눈 값이 물리적 전송이 필요한지 여부를 결정합니다.

## 시험 핵심 포인트

- 시나리오에 따라 Storage Gateway, DataSync, Transfer Family, Snowball 또는 Transfer Acceleration 중에서 선택하십시오.
- 멀티파트 업로드, 병렬 요청, 바이트 범위 가져오기, 접두사 등 S3 성능 기법을 적용하십시오.
- 파일, 블록 및 테이프 용도에 맞는 하이브리드 스토리지 솔루션을 선택하십시오.
- S3를 사용해 미래 요구 사항에 맞게 확장되는 스토리지를 결정하십시오.
- 전송 시간을 계산하여 네트워크 전송과 물리적 전송 중 선택하십시오.

## 요약

- S3는 접두사와 병렬 처리를 통해 확장됩니다. 멀티파트 업로드와 Transfer Acceleration은 대용량 및 원거리 업로드 속도를 높입니다.
- Storage Gateway는 로컬 캐시를 통해 클라우드 스토리지에 대한 온프레미스 액세스를 유지합니다.
- DataSync는 병렬 처리, 무결성 검사 및 예약 기능으로 대용량 데이터 세트를 이동합니다.
- Transfer Family는 S3 또는 EFS로 연결되는 관리형 SFTP, FTPS, FTP 및 AS2를 제공합니다.
- Snowball Edge는 네트워크가 약한 환경에서 대량 데이터를 처리합니다.
- 항상 대역폭 대비 데이터 크기를 계산하십시오.
