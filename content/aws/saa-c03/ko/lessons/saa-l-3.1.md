---
id: saa-l-3.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.1]
lang: ko
title: "고성능 블록 및 파일 스토리지: EBS, instance store, EFS 및 FSx"
summary: "블록이나 파일 스토리지를 선택하기 전에 IOPS, 처리량, 지연 시간, 공유 및 장애 요구 사항을 분리하십시오."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types"
    checked: 2026-12-23
    expect: ["80,000", "256,000", "st1", "sc1"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html
    title: "Amazon EBS General Purpose SSD volumes"
    checked: 2026-12-23
    expect: ["125 mib/s", "500 iops per gib"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/provisioned-iops.html
    title: "Amazon EBS Provisioned IOPS SSD volumes"
    checked: 2026-12-23
    expect: ["block express", "april 30, 2025"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-volumes.html
    title: "AWS CLI reference: ec2 describe-volumes"
    checked: 2026-12-23
    expect: ["volume-id", "throughput"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/InstanceStorage.html
    title: "Amazon EC2 instance store"
    checked: 2026-12-23
    expect: ["instance store", "temporary"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/performance.html
    title: "Amazon EFS performance"
    checked: 2026-12-23
    expect: ["elastic", "provisioned", "bursting"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html
    title: "What is Amazon FSx for Windows File Server?"
    checked: 2026-12-23
    expect: ["smb", "active directory"]
  - url: https://docs.aws.amazon.com/fsx/latest/LustreGuide/what-is.html
    title: "What is Amazon FSx for Lustre?"
    checked: 2026-12-23
    expect: ["lustre", "amazon s3"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 팀에 서로 다른 네 가지 스토리지 요청이 있습니다
한 분석 회사가 EC2에서 PostgreSQL 데이터베이스를 운영합니다. 작은 무작위 쓰기는 피크 수요에서 안정적인 지연 시간이 필요합니다. 배치 워커는 대용량 순차 파일용 처리량이 필요합니다. 여러 AZ의 Linux 앱 서버는 보고서 디렉터리 하나를 동시에 마운트해야 합니다. Windows 팀은 Active Directory로 제어되는 SMB 액세스가 필요합니다. 구매 요청서는 네 가지 모두 빠른 스토리지로 부르지만 변경 티켓에는 각각 별도의 성능 및 액세스 목표가 필요합니다.
:::

## 성능 단위와 공유 모델을 정의하십시오

IOPS는 초당 작업 수를, 처리량은 초당 바이트 수를, 지연 시간은 작업 소요 시간을 측정합니다. 애플리케이션이 평균 16 KiB 작업을 초당 18,000회 발생시키면 단순 계산상 대역폭은 약 281 MiB/s입니다. 한쪽 제한에 걸리면 완료 작업 수가 기대에 못 미칠 수 있으므로 두 수치를 모두 확인하십시오. 요청 크기가 다르면 같은 작업 수도 이동하는 데이터양이 달라집니다. 읽기·쓰기 비율, 대기열 깊이 및 백분위수 지연 시간을 측정하십시오.

블록 장치는 OS에 볼륨을 제공합니다. 파일 서비스는 NFS나 SMB 같은 프로토콜로 공유 경로 집합을 노출합니다. 서로 다른 머신의 프로세스가 한 디렉터리에 동시 읽기·쓰기를 해야 하는지 결정하십시오. 블록 볼륨을 연결하는 것만으로 공유 파일 의미 체계가 생기지는 않습니다. 공유 블록 장치를 지원하는 클러스터 시스템에도 적절한 조정이 필요합니다.

| 워크로드 | 후보 | 테스트할 사항 |
|---|---|---|
| EC2 부팅 디스크 또는 일반 블록 | EBS gp3 | 볼륨과 인스턴스의 IOPS 및 처리량 한도 |
| 엄격한 지연 목표의 지속 트랜잭션 I/O | 호환 인스턴스 기반 EBS io2 Block Express | 테스트 대기열 깊이에서의 쓰기 지연 및 처리량 |
| EBS의 대용량 순차 파일 | 적합 시 EBS st1 | 버스트 잔량을 포함한 전체 실행 성능 |
| 재생성 가능한 임시 스크래치 데이터 | EC2 instance store | 재구축 시간 및 워커 소실 시 동작 |
| AZ 전반의 Linux 보고서 디렉터리 동시 접근 | Regional Amazon EFS | NFS 마운트, 작업 지연 및 처리량 모드 |
| 디렉터리 자격 증명을 쓰는 Windows 공유 | Amazon FSx for Windows File Server | SMB 경로, Active Directory 권한 및 필요 가용성 |
| Lustre 인터페이스와 S3 연동 분산 컴퓨팅 | Amazon FSx for Lustre | 병렬 처리 처리량 및 출력 지속 방식 |

## 실제 인스턴스 한도와 EBS 구성을 비교하십시오

[EBS gp3 참조](https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html)는 기본 3,000 IOPS와 125 MiB/s 처리량을 명시합니다. 충분한 볼륨 크기와 필요한 프로비저닝 비율을 갖추면 현재 AWS 리전 최대치는 80,000 IOPS 및 2,000 MiB/s에 달합니다. AWS Outposts는 별도 한도를 가집니다. 프로비저닝 성능 상향은 논리 디스크 확장과 별개입니다. 예를 들어 GiB당 500 IOPS 비율에서 80,000 IOPS 상한에는 최소 160 GiB가 필요합니다.

AWS는 이전 볼륨을 포함한 모든 io2 볼륨이 Block Express 아키텍처를 사용한다고 문서화합니다. 호환 Nitro 기반 인스턴스에서 io2는 문서 조건하에 최대 256,000 IOPS 및 4,000 MiB/s를 지원할 수 있습니다. [EBS 볼륨 유형 표](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html)는 기존 gp2와 io1 한도도 구분합니다. 설계 시 인스턴스 대역폭 및 IOPS 상한을 사용하십시오. 볼륨 성능만 높여서는 작은 인스턴스가 EBS 한도를 넘을 수 없습니다.

단일 AZ 볼륨은 해당 AZ 안에 중복 저장합니다. 지원되는 경우 gp3 및 io2 Multi-AZ 볼륨은 별도 대기 AZ로 동기 복제합니다. 대기 복제본은 장애 조치 전까지 읽기·쓰기에 사용할 수 없습니다. 대기 AZ의 앱 및 인스턴스 복구 경로를 사전에 리허설하고 교차 AZ 복사에 따른 쓰기 지연을 측정하십시오.

## 테스트에 사용한 EBS 구성을 점검하십시오

[AWS CLI describe-volumes 예제](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-volumes.html#examples)에 따라 볼륨 ID로 프로비저닝된 IOPS, 처리량 및 연결 영역을 읽기 전용으로 조회합니다. 예시 ID와 리전을 샌드박스 리소스로 교체하십시오.

```bash
aws ec2 describe-volumes --region eu-west-1 \
  --volume-ids vol-0123456789abcdef0 \
  --query 'Volumes[0].{Type:VolumeType,SizeGiB:Size,IOPS:Iops,ThroughputMiBs:Throughput,AZ:AvailabilityZone}' \
  --output json
```

아래 시뮬레이션 gp3 구성은 의도적으로 부족하게 프로비저닝한 예시입니다. 앱이 18,000 IOPS와 약 281 MiB/s를 요구하면 두 프로비저닝 값을 모두 초과합니다.

```json
{"Type": "gp3", "SizeGiB": 256, "IOPS": 12000, "ThroughputMiBs": 250, "AZ": "eu-west-1a"}
```

io2 비용을 지불하기 전에 적절히 산정한 gp3와 io2를 동일한 대표 테스트로 비교하십시오. 임시 볼륨에 실제 읽기·쓰기 비율을 적용해 백분위수 지연, 작업 수, 대역폭 및 EC2 인스턴스 유형을 기록하고, 다른 연결 볼륨도 동시에 활성화해 인스턴스 수준 경합을 확인하십시오.

큰 블록을 스트리밍하는 배치 작업에서는 가장 빠른 1분이 아니라 입력 전체 처리량을 기록하십시오. 1,024 GiB를 1시간에 읽는 데만 평균 약 291 MiB/s가 필요합니다. 읽기와 쓰기가 같은 경로를 공유하면 쓰기량을 더하고 앱 작업 시간을 남기십시오. 캐시 워밍 후 결과와 느린 스토리지 특성을 드러내는 대용량 데이터를 모두 비교하십시오.

## 파일 경로와 장애 동작을 검증하십시오

Linux 보고서 디렉터리는 클라이언트가 있는 각 AZ에 Regional Amazon EFS 마운트 대상을 배치하십시오. 활동이 변동적이고 수요를 따라가야 하면 Elastic 처리량을 선택하고, 운영 모델에 맞으면 Provisioned나 Bursting을 평가하십시오. 서로 다른 두 서브넷에서 마운트해 앱 자격 증명으로 읽기·쓰기를 확인하십시오. Windows와 Active Directory 인증에는 FSx for Windows File Server로 SMB 액세스를 테스트하십시오.

보고서를 여는 시간과 내용을 읽는 시간을 기록하십시오. 큰 파일 전송은 처리량을 측정하지만 수많은 작은 보고서 나열 및 열기는 메타데이터 작업도 함께 검증합니다.

instance store는 호스트에 연결된 임시 블록 장치입니다. 영구 입력으로 재구성할 수 있는 스크래치 공간에 적합하지만, 중간 상태가 필요하면 작업 종료 시점 예약 복사만으로는 부족합니다. 영구 스토리지의 앱 체크포인트로 재시작을 리허설하십시오. S3 연동 고처리량 병렬 파일 시스템이 필요하면 예상 클라이언트 수로 FSx for Lustre를 평가하십시오.

:::exam-lens I/O 및 액세스 요구 사항을 스토리지 유형에 맞추십시오
볼륨과 인스턴스에서 IOPS, 처리량 및 지연 시간을 각각 확인하십시오. 블록 장치에는 블록 스토리지를, 공유 파일 동시 접근에는 EFS나 적합한 FSx 서비스를 선택하십시오. AZ 복원력은 동시 접근 및 특정 시점 복구와 별도로 검증하십시오.
:::
