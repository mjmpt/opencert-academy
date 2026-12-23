---
id: saa-l-3.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.1]
lang: ko
title: "S3 성능, 하이브리드 스토리지 및 데이터 이동: Storage Gateway, DataSync 및 Transfer Family"
summary: "상시 하이브리드 액세스, 파트너 전송 및 대량 마이그레이션을 구분하고 Amazon S3 성능과 전송 처리량을 검증합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/optimizing-performance.html
    title: "Best practices for optimizing Amazon S3 performance"
    checked: 2026-12-23
    expect: ["partitioned prefix", "503"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/upload-objects.html
    title: "Uploading S3 objects"
    checked: 2026-12-23
    expect: ["50 tb", "5 gb"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/qfacts.html
    title: "Amazon S3 multipart upload limits"
    checked: 2026-12-23
    expect: ["48.8 tib", "10,000"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/transfer-acceleration-examples.html
    title: "Enabling and using S3 Transfer Acceleration"
    checked: 2026-12-23
    expect: ["use_accelerate_endpoint", "s3-accelerate.amazonaws.com"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/selecting-content-from-objects.html
    title: "Querying data in place with Amazon S3 Select"
    checked: 2026-12-23
    expect: ["no longer available to new customers"]
  - url: https://docs.aws.amazon.com/storagegateway/latest/userguide/WhatIsStorageGateway.html
    title: "What is AWS Storage Gateway?"
    checked: 2026-12-23
    expect: ["storage gateway", "file gateway"]
  - url: https://docs.aws.amazon.com/datasync/latest/userguide/choosing-task-mode.html
    title: "Choosing an AWS DataSync task mode"
    checked: 2026-12-23
    expect: ["enhanced mode", "basic mode"]
  - url: https://docs.aws.amazon.com/transfer/latest/userguide/what-is-aws-transfer-family.html
    title: "What is AWS Transfer Family?"
    checked: 2026-12-23
    expect: ["sftp", "as2"]
  - url: https://docs.aws.amazon.com/transfer/latest/userguide/create-as2-transfer-server.html
    title: "Create a Transfer Family AS2 server"
    checked: 2026-12-23
    expect: ["vpc hosted", "amazon s3"]
  - url: https://docs.aws.amazon.com/snowball/latest/developer-guide/snowball-edge-availability-change.html
    title: "AWS Snowball Edge availability change"
    checked: 2026-12-23
    expect: ["new customers", "data transfer terminal"]
  - url: https://docs.aws.amazon.com/datatransferterminal/latest/userguide/what-is-dtt.html
    title: "What is AWS Data Transfer Terminal?"
    checked: 2026-12-23
    expect: ["reservation", "enterprise support"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 한 스튜디오에 네 가지 데이터 이동 문제가 있습니다
한 영화 스튜디오가 여전히 온프레미스 파일 공유에서 영상을 편집합니다. 원격 팀은 다른 대륙에서 클립을 올리고, 파트너는 매일 SFTP 패키지를 보내며, 아카이브 팀은 10페타바이트를 이전해야 합니다. 운영 티켓은 각 경로의 완료 증적을 요구합니다. 최신 영상은 전체 아카이브 복사가 끝나기 전에 렌더링 작업에서 쓸 수 있어야 합니다.
:::

## 각 클라이언트가 하려는 작업을 식별하십시오

| 워크로드 | 후보 | 확인 사항 |
|---|---|---|
| 편집자가 클라우드 기반 로컬 공유를 계속 사용 | S3 File Gateway | 캐시 동작, 업로드 완료 및 로컬 액세스 |
| 원격 팀이 지원 범용 버킷에 대용량 객체 업로드 | S3 Transfer Acceleration 및 멀티파트 업로드 | 표준 경로 대비 소요 시간, 완료율 및 비용 |
| 파트너가 기존 클라이언트로 SFTP 패키지 전송 | AWS Transfer Family | 엔드포인트 도달성, ID 매핑 및 지정 위치 도착 |
| 가용 네트워크로 대용량 아카이브 복사 | AWS DataSync | 유효 처리량, 파일 수, 권한 및 검증 결과 |
| 네트워크 용량이 기한에 부족함 | 연결 증설 또는 적격 물리적 전송 옵션 | 제공 여부, 실측 수집 속도, 취급 시간 및 검증 |

S3 File Gateway는 NFS나 SMB 공유를 노출하고 로컬 캐시와 함께 S3를 사용합니다. 파일 변경 주체와 클라우드 소비자의 완료 시점을 계획하십시오. Gateway 공유는 S3 직접 쓰기를 로컬 파일 서버의 동시 편집과 동일하게 만들지 않습니다. 다른 인터페이스로는 iSCSI의 Volume Gateway와 가상 테이프 라이브러리의 Tape Gateway가 있습니다.

AWS Transfer Family는 파트너의 SFTP 연결을 처리합니다. 프로토콜, 엔드포인트 유형, 자격 증명 공급자 및 스토리지 호환성을 확인하십시오. 예를 들어 AS2 서버는 S3와 VPC 호스팅 엔드포인트를 씁니다. 운영 도입 전 임시 자격 증명으로 거부 경로도 테스트하십시오.

## 요청 패턴에 맞춰 S3 성능을 조정하십시오

워커가 서로 다른 객체 그룹을 병렬로 읽도록 키 접두사를 설계하십시오. 문서는 파티셔닝된 접두사당 최소 초당 3,500건 쓰기 또는 11,000건 GET/HEAD 기준 요청률을 제시합니다. 새 트래픽이 초기 확장을 앞서면 HTTP 503 Slow Down이 발생할 수 있습니다. 동시성을 점진적으로 높이고 지터 포함 백오프로 재시도하십시오.

멀티파트 업로드는 대용량 객체의 각 파트를 병렬로 업로드하고 실패 파트만 재시도할 수 있습니다. 현재 AWS 문서는 단일 PUT 5 GB, 멀티파트 최대 객체 48.8 TiB를 명시합니다. 미완료 멀티파트 업로드를 중단하는 수명 주기 규칙을 고려하십시오.

바이트 범위 GET 요청으로 필요한 바이트만 가져올 수 있습니다. 분석용 구조화 데이터에는 Athena 같은 쿼리 엔진을 평가하십시오. Amazon S3 Select는 기존 고객에게는 계속 제공되지만 신규 고객에게는 더 이상 제공되지 않습니다. 공유 POSIX/SMB 파일 시스템이 필요하면 해당 서비스를 테스트하십시오.

## 표준 및 가속 업로드 경로를 비교하십시오

[AWS S3 Transfer Acceleration 가이드](https://docs.aws.amazon.com/AmazonS3/latest/userguide/transfer-acceleration-examples.html)는 `use_accelerate_endpoint` 설정으로 가속 엔드포인트를 선택하는 방법을 보여 줍니다. Transfer Acceleration이 이미 활성화된 샌드박스에서 별도 프로필로 비교하십시오. 버킷과 샘플 파일을 교체하고 같은 리전을 지정하십시오.

```bash
aws configure set s3.use_accelerate_endpoint false --profile studio-standard
aws configure set s3.use_accelerate_endpoint true --profile studio-accelerated

time aws --profile studio-standard s3 cp sample-clip.mov \
  s3://studio-uploads-training/benchmarks/standard.mov
time aws --profile studio-accelerated s3 cp sample-clip.mov \
  s3://studio-uploads-training/benchmarks/accelerated.mov
```

느리다고 보고된 원격 위치에서 파일·버킷·클라이언트·링크를 고정하고 여러 차례 순서를 바꿔 실행하십시오. 두 객체의 크기와 무결성을 확인하고 측정 시간 및 요금 추정치를 보관하십시오.

## 유효 처리량으로 아카이브 마이그레이션을 산정하십시오

DataSync는 지원 위치 간에 일정에 따라 데이터를 이동합니다. 에이전트 필요 여부를 확인하고 작업 모드를 선택하십시오. Enhanced mode는 나열·준비·전송·검증을 겹쳐 수행하며 Basic mode는 순차 실행하고 항목 수 할당량이 있습니다. 대표 샘플로 측정하고 최종 증분 실행 시간을 잡으십시오.

십진 10페타바이트를 유효 800 Mbps로 보내면 약 1억 초(연속 3.17년), 유효 25 Gbps에서도 페이로드만 약 37일이 걸립니다. 나열, 작은 파일 오버헤드, 검증, 작업 중 변경분을 더하고 미렌더링 영상을 우선 전송하십시오.

AWS Snowball Edge는 AWS 가용성 변경에 따라 기존 고객으로 제한됩니다. 신규 고객은 더 높은 대역폭 연결, 파트너 마이그레이션 또는 AWS Data Transfer Terminal을 평가할 수 있습니다. 문서는 직접 이용을 AWS Enterprise Support 고객으로 제한하고 나머지는 AWS Support로 안내합니다. 운송 및 스테이징 시간도 일정에 포함하십시오.

:::exam-lens 인터페이스, 전송 패턴 및 기한을 일치시키십시오
Storage Gateway는 상시 하이브리드 액세스, DataSync는 지원 위치 간 데이터셋 전송, Transfer Family는 파트너 전송 프로토콜에 맞습니다. 멀티파트와 Transfer Acceleration은 개별 업로드 성능을 다룹니다. 유효 전송률과 현재 제품 가용성으로 마이그레이션 경로를 선택하십시오.
:::
