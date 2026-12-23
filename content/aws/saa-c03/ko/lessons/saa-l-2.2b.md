---
id: saa-l-2.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: ko
title: "재해 복구 전략: RPO, RTO 및 네 가지 DR 패턴"
summary: "복구 전략을 선택하고 리전 복구 훈련에서 복구 시점과 서비스 복구 시간을 검증합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html
    title: "Disaster recovery options in the cloud"
    checked: 2026-12-23
    expect: ["pilot light", "warm standby", "backup and restore"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/business-continuity-plan-bcp.html
    title: "Business continuity plan (BCP)"
    checked: 2026-12-23
    expect: ["recovery time objective", "recovery point objective"]
  - url: https://docs.aws.amazon.com/drs/latest/userguide/what-is-drs.html
    title: "What is AWS Elastic Disaster Recovery?"
    checked: 2026-12-23
    expect: ["disaster recovery", "recovery instances"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/restore-testing.html
    title: "AWS Backup restore testing"
    checked: 2026-12-23
    expect: ["restore testing plan", "validation"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/backup/describe-restore-job.html
    title: "AWS CLI reference: backup describe-restore-job"
    checked: 2026-12-23
    expect: ["--restore-job-id", "validationstatus"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
    title: "Configuring DNS failover"
    checked: 2026-12-23
    expect: ["health check", "failover"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 예약 서비스를 한 시간 안에 복구해야 합니다
한 병원 그룹이 프랑크푸르트 리전에서 환자 예약 서비스를 운영합니다. 리전 장애가 발생하면 복구 시점 목표는 5분, 복구 시간 목표는 한 시간입니다. 현재 백업은 매일 밤 실행되고 프랑크푸르트에 남습니다. 담당자는 복구 전략을 고르고 복구 환경에서 예약 절차 전체를 확인한 후 새 예약을 받아도 되는 시점을 접수팀에 알려야 합니다.
:::

## 복구 환경을 설계하기 전에 두 목표를 정의합니다

복구 시점 목표(RPO)는 업무에서 허용할 수 있는 데이터 손실을 서비스 중단 전의 시간으로 나타냅니다. 모의 중단이 14:00 UTC에 시작되면 5분 목표를 달성하려면 적어도 13:55까지의 변경 사항을 복구해야 합니다. 복구한 데이터베이스에 13:57에 생성한 레코드가 있더라도 그 이전 트랜잭션이 모두 보존되었는지 확인해야 합니다. 테스트 데이터에 순서가 있는 확인용 레코드를 넣습니다. 복구할 수 있는 가장 최근 시점과 중간에 빠진 레코드를 확인합니다. 예약 정보와 예약 완료에 필요한 관련 이벤트도 검증합니다.

복구 시간 목표(RTO)는 중단부터 합의한 서비스 수준으로 돌아오면서 허용되는 시간입니다. 이 예에서는 운영자가 14:06에 경보를 확인하더라도 14:00에 측정을 시작합니다. 감지, 의사 결정, 리소스 준비, 애플리케이션 확인, 클라이언트의 서비스 재개에 걸린 시간을 포함합니다. 합의된 부하를 받는 복구 리전에서 예약 절차가 처음 완료되는 시간을 기록합니다. 데이터베이스가 사용 가능한 상태가 되는 것은 그 과정의 한 단계입니다.

목표마다 적용 범위를 기록합니다. 예약 서비스는 알림 이메일을 반나절 미룰 수 있어도 한 시간 안에 예약 기능을 복구해야 할 수 있습니다. 알림 큐에 별도의 복구 요구 사항과 재처리 절차를 둡니다. 리전 장애를 대비해 복구 환경에서 인프라 정의, 애플리케이션 이미지, 자격 증명 구성, 운영 절차서에 접근할 수 있도록 합니다.

## 미리 실행할 구성 요소를 결정합니다

[AWS 재해 복구 백서](https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html)는 네 가지 구성을 비교합니다. 실제 RTO와 RPO는 워크로드마다 다릅니다. 훈련에서 측정한 결과를 바탕으로 구현한 구성이 목표를 충족하는지 확인합니다.

| 전략 | 장애 전에 준비하는 것 | 사용자에게 서비스를 제공하는 데 필요한 작업 |
|---|---|---|
| 백업 및 복원 | 복구 가능한 데이터와 환경을 다시 만드는 방법 | 데이터를 복원하고 환경을 배포한 뒤 애플리케이션을 확인하고 사용자를 연결합니다 |
| Pilot light | 복제 데이터와 데이터를 받는 데 필요한 핵심 인프라 | 애플리케이션을 배포하거나 시작하고 복구 데이터를 사용할 수 있게 한 뒤 규모를 확장합니다 |
| Warm standby | 축소된 용량으로 실행하는 전체 환경 | 복구에 맞게 데이터 접근을 구성하고 운영 수요에 맞춰 용량을 늘립니다 |
| 여러 사이트의 액티브-액티브 | 여러 사이트에서 운영 트래픽을 이미 처리하는 환경 | 설정된 쓰기 및 일관성 설계에 따라 용량과 트래픽을 조정합니다 |

Pilot light는 요청을 처리하기 전에 일부 애플리케이션 구성 요소를 활성화해야 합니다. Warm standby는 축소된 용량으로 이미 요청을 처리할 수 있습니다. Writer가 하나인 데이터베이스에서 기본 리전에 writer가 남아 있더라도 복구 환경에서 읽기 및 상태 점검을 수행할 수 있습니다. 워크로드에 필요한 쓰기 경로가 어떤 방식으로 복구되는지 확인합니다. 예약을 받기 전에 복제본을 승격해야 한다면 그 시간도 따로 측정합니다. 액티브-액티브에는 쓰기 주체를 명시하거나 애플리케이션의 동시성 모델을 지원하는 데이터 계층이 필요합니다. 트래픽을 두 리전에 보내는 것만으로 같은 예약에 대한 동시 수정이 해결되지는 않습니다.

병원은 대기 환경 운영 비용과 pilot light 훈련의 측정값을 비교합니다. 데이터가 이미 복제된 상태에서 용량 배포에 20분이 걸렸다면 나머지 절차도 측정합니다. 의사 결정 10분, 데이터 복구 10분, 클라이언트 확인 20분이면 정확히 한 시간이 됩니다. 각 단계의 소요 시간과 담당자를 운영 절차서에 기록합니다. 여러 훈련에서 pilot light의 활성화가 너무 늦거나 일정하지 않으면 축소된 용량의 상시 대기 환경을 검토합니다.

AWS Elastic Disaster Recovery는 원본 서버의 데이터를 스테이징 영역에 계속 복제하고 필요할 때 복구 인스턴스를 시작할 수 있습니다. 서버 단위 복구가 필요할 때 적합합니다. 복구한 서버가 공용 서비스에 접근하는 방법과 트래픽이 서버까지 도달하는 경로도 측정합니다. AWS Backup은 예약된 백업과 지원되는 복제 및 복원 작업을 자동화할 수 있습니다. 복제는 최신 사본을 유지하지만 실수로 삭제한 내용도 전파할 수 있습니다. 복구 지점을 사용하면 이전 상태를 확인하고 복원할 수 있습니다.

## 복원 테스트 기록을 읽고 애플리케이션을 확인합니다

[AWS Backup 복원 테스트](https://docs.aws.amazon.com/aws-backup/latest/devguide/restore-testing.html)는 지원되는 리소스를 복구 지점에서 복원하는 작업을 예약하고 완료 시간을 기록합니다. 선택적인 검증에서 복원 데이터가 검사에 통과했는지 별도로 기록할 수 있습니다. 샌드박스에 복원 테스트 작업이 있으면 작업과 같은 리전에서 조회합니다. 다음 읽기 전용 명령은 [AWS CLI 참조](https://docs.aws.amazon.com/cli/latest/reference/backup/describe-restore-job.html)의 응답 필드 일부를 표시합니다. 예시 작업 ID를 실제 값으로 바꿉니다.

```bash
restore_job_id='11111111-2222-4333-8444-555555555555'
aws backup describe-restore-job --region eu-west-1 \
  --restore-job-id "$restore_job_id" \
  --query '{Status:Status,ValidationStatus:ValidationStatus,CreationDate:CreationDate,CompletionDate:CompletionDate}' \
  --output json
```

작업의 생성 및 완료 시간을 기록합니다. 검증 결과가 있다면 실제 데이터 검사와 함께 확인합니다. 검증 기간이 종료되고 테스트 리소스가 삭제 대상이 되기 전에 격리된 복원 리소스에 대해 검사를 실행합니다. 합성 예약 데이터를 사용합니다. 알려진 확인용 레코드가 있고 예약 애플리케이션에서 조회할 수 있는지 확인합니다. 테스트 리소스에서 지원한다면 삭제 가능한 예약을 생성한 뒤 다시 읽습니다. 복구된 레코드의 시각과 예약이 성공한 시각을 훈련 기록에 남깁니다.

복원 작업은 성공했지만 검증에 실패했다면 선택한 데이터, 빠진 종속 구성 요소, 애플리케이션 설정을 확인합니다. 애플리케이션 검사 전에 복원 작업이 실패했다면 작업 오류를 기록하고 다음 시도 전에 필요한 리소스 구성과 복구 지점을 비교합니다.

## 리전 장애 훈련의 결과를 계산합니다

이 모의 훈련은 AWS 재해 복구 전략을 병원 사례에 적용합니다. 타임스탬프는 가상의 관찰값입니다. 실제 복구 시간은 워크로드에 맞는 훈련으로 측정합니다.

```oca-walkthrough
{
  "id": "saa-l-2-2b-dr-exercise",
  "mode": "flow",
  "platform": "AWS",
  "title": "두 복구 목표를 측정합니다",
  "caption": "AWS 재해 복구 백서를 바탕으로 만든 병원 모의 훈련입니다.",
  "trademark": "AWS는 Amazon.com, Inc. 또는 그 계열사의 상표입니다. OpenCert Academy는 AWS와 제휴 관계가 없습니다.",
  "nodes": [
    {
      "id": "outage",
      "label": "서비스 중단",
      "sub": "14:00 UTC"
    },
    {
      "id": "data",
      "label": "복구 시점 확인",
      "sub": "13:56 UTC"
    },
    {
      "id": "ready",
      "label": "복구 엔드포인트 열기",
      "sub": "14:46 UTC"
    },
    {
      "id": "client",
      "label": "클라이언트 예약 완료",
      "sub": "14:52 UTC"
    }
  ],
  "steps": [
    {
      "label": "RTO 측정을 시작합니다",
      "note": "14:00 UTC에 서비스가 중단됩니다. 감지 및 승인에 걸린 시간도 측정에 포함합니다.",
      "activeNodes": [
        "outage"
      ]
    },
    {
      "label": "복구한 데이터의 시점을 측정합니다",
      "note": "확인된 복구 시점은 13:56 UTC입니다. 차이는 4분이므로 5분의 RPO를 충족합니다.",
      "activeNodes": [
        "data"
      ]
    },
    {
      "label": "복구 엔드포인트를 확인합니다",
      "note": "팀은 14:46 UTC에 복구 리전에서 쓰기를 확인하고 트래픽 전환을 활성화합니다.",
      "activeNodes": [
        "ready"
      ]
    },
    {
      "label": "서비스 복구를 측정합니다",
      "note": "외부 프로브는 14:52 UTC에 합의한 서비스 수준으로 예약을 완료합니다. 52분의 RTO는 1시간 목표를 충족합니다.",
      "activeNodes": [
        "client"
      ]
    }
  ]
}
```

사용자 트래픽을 전환하기 전에 선택한 복구 시점, 쓰기 가능한 엔드포인트, 동작하는 종속 구성 요소를 확인합니다. 평소 사용하는 DNS 확인자를 사용하는 클라이언트에서 Route 53 변경을 연습합니다. 일부 클라이언트에는 이전 DNS 응답이 캐시되어 있을 수 있습니다. 장애 후 이전 기본 리전에 대한 쓰기를 막는 방법을 확인합니다. 복귀 시 트래픽을 보내기 전에 이미 수락한 쓰기를 대조합니다. 복구 경로의 애플리케이션 용량, 관련 리전 서비스 할당량, 파트너 접근 제어도 확인합니다.

다른 훈련에서 43분 만에 서비스를 복구했지만 복구한 시점이 13:52라면 한 시간의 RTO는 충족하지만 5분의 RPO를 3분 초과합니다. 가장 최근에 사용할 수 있는 사본과 장애 시점 사이의 차이를 조사합니다. 웹 계층의 용량을 늘리면 서비스 재개 시간을 줄일 수 있습니다. 더 최신 시점의 복구가 필요하면 데이터 수집과 복원 방식을 점검합니다.

:::exam-lens 요구 사항에 따라 비용과 복구 작업을 비교합니다
환경을 다시 구성하는 데 몇 시간이 허용되면 예약된 복구 지점이 데이터 손실 목표를 충족하는지 확인합니다. 더 빠른 복구가 필요하면 복구 사이트에서 이미 작동하는 구성 요소와 시작하거나 확장할 구성 요소를 확인합니다. 복구한 시점과 클라이언트 작업 완료 시간을 각각의 목표와 비교합니다.
:::
