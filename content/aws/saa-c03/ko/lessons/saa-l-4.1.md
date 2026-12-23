---
id: saa-l-4.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.1]
lang: ko
title: "비용 최적화 스토리지: S3 스토리지 클래스, Lifecycle 정책 및 적정 크기의 EBS"
summary: "접근 패턴, 보존 요구 사항, 샘플 복원에 걸리는 시간을 기준으로 스토리지 절감액을 추정합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes"
    checked: 2026-12-23
    expect: ["intelligent-tiering", "glacier", "minimum storage duration"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-transition-general-considerations.html
    title: "Transitioning objects using Amazon S3 Lifecycle"
    checked: 2026-12-23
    expect: ["128 kb", "transition request"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-configuration-examples.html
    title: "Examples of S3 Lifecycle configurations"
    checked: 2026-12-23
    expect: ["abortincompletemultipartupload", "noncurrent"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html
    title: "AWS CLI reference: get-bucket-lifecycle-configuration"
    checked: 2026-12-23
    expect: ["lifecycle configuration", "rules"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types"
    checked: 2026-12-23
    expect: ["gp3", "io2"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-modify-volume.html
    title: "Modify a volume with Elastic Volumes"
    checked: 2026-12-23
    expect: ["can't decrease", "volume size"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/snapshot-archive.html
    title: "Archive Amazon EBS snapshots"
    checked: 2026-12-23
    expect: ["full snapshot", "archive tier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 오래된 영상은 비용이 크지만 편집자는 여전히 필요로 합니다
미디어 회사는 최근 편집 영상과 장기 보존 원본을 하나의 S3 bucket에 보관합니다. 6개월 넘은 객체 대부분이 거의 사용되지 않는데도 스토리지 비용은 늘어납니다. 편집자는 최근 두 달의 영상을 즉시 사용해야 합니다. 오래된 프로젝트는 복원 지연을 문서화한다면 archive에서 복원을 기다릴 수 있습니다. 같은 계정에 변경된 데이터베이스 workload용 EBS volume도 provisioned 상태로 있습니다. 팀은 archive를 이동하기 전에 전체 비용을 비교하고 복원을 테스트해야 합니다.
:::

## 예상 조회와 복원 기한에 따라 객체를 묶습니다

| 접근 패턴 | 평가할 S3 스토리지 클래스 | 비용 또는 시간 고려 사항 |
|---|---|---|
| 새 프로젝트를 자주 편집하고 사용량을 예측하기 어려움 | S3 Standard | GB당 retrieval 비용 없이 즉시 접근 |
| 게시 후 접근 패턴이 달라짐 | S3 Intelligent-Tiering | 적격 객체에 모니터링 및 자동화 비용이 발생하며 선택형 archive tier에는 복원 지연이 있음 |
| 오래된 프로젝트를 가끔 즉시 접근해야 함 | S3 Standard-IA | GB당 retrieval 비용과 최소 스토리지 기간 또는 객체 크기 비용 |
| 재생성 가능한 데이터셋 사용량이 적음 | S3 One Zone-IA | 한 AZ 스토리지 경계의 낮은 스토리지 비용 |
| archive 객체를 가끔 즉시 검색해야 함 | S3 Glacier Instant Retrieval | 최소 기간, 최소 청구 객체 크기 및 retrieval 비용 |
| 원본 영상 복원은 기다릴 수 있음 | S3 Glacier Flexible Retrieval 또는 S3 Glacier Deep Archive | 복원 시간, retrieval 옵션, 최소 보존 기간 고려 |

법무 또는 기록 담당자에게 어떤 객체를 얼마나 오래 보존해야 하는지 묻습니다. 편집자에게 가장 오래된 영상에서 중요한 복원 시간을 확인합니다. 이 답변으로 이동, 만료, 복원 대상이 결정됩니다. bucket 전체에 하나의 스토리지 가격을 적용하지 말고 객체 그룹별 비용을 산정합니다. 저장 바이트, 객체 수, 수집 및 전환 요청, retrieval volume, 최소 기간, 보존된 이전 버전을 따로 계산합니다. GB당 스토리지 가격이 낮아도 각 객체가 작거나 자주 접근되거나 최소 기간 전에 삭제되면 전체 비용이 더 커질 수 있습니다.

예를 들어 두 정책이 오래된 영상의 월 스토리지 비용을 비슷한 금액만큼 줄일 수 있습니다. 하나가 S3 Glacier Flexible Retrieval에 저장한다면 편집자는 원본을 읽기 전에 복원을 기다려야 합니다. 편집자가 오래된 파일을 일주일에 여러 번 바로 열어야 한다면 즉시 접근 tier가 운영 결과에 더 적합할 수 있습니다. 직전 기간에 기록된 접근 내역을 사용하고 평소보다 복원량이 많은 달도 비교에 포함합니다. 격리된 테스트에서 영상 수집, 검색, 복원, 열기에 걸리는 시간을 측정합니다.

## 적격 prefix 하나에 Lifecycle 규칙을 적용합니다

AWS는 객체 전환 및 불완전 multipart upload 중단을 위한 [Lifecycle 구성 예제](https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-configuration-examples.html)를 제공합니다. 아래 JSON은 이 예제를 교육용 prefix에 맞춰 두 동작으로 나눠 적용합니다. 검토 자료로 사용합니다. 기간은 교육용 선택값이며 실제 bucket을 바꾸기 전에 전체 구성을 검토해야 합니다.

```json
{
  "Rules": [
    {
      "ID": "training-footage-transition",
      "Filter": {"Prefix": "training/footage/"},
      "Status": "Enabled",
      "Transitions": [
        {"Days": 60, "StorageClass": "STANDARD_IA"},
        {"Days": 180, "StorageClass": "GLACIER"}
      ]
    },
    {
      "ID": "training-abort-incomplete-upload",
      "Filter": {"Prefix": "training/footage/"},
      "Status": "Enabled",
      "AbortIncompleteMultipartUpload": {"DaysAfterInitiation": 7}
    }
  ]
}
```

전환 기간은 객체 생성 시점부터 계산됩니다. 180일째에 Standard-IA로 전환된 적격 객체는 그 tier에서 약 120일을 보낸 상태입니다. 선택한 클래스의 허용 전환과 조기 삭제 비용을 확인합니다. 보존 목표보다 먼저 현재 객체를 삭제할 수 있는 규칙도 확인해야 합니다. abort 동작은 지정한 기간이 지나면 불완전 upload part를 제거하고 완료된 영상은 그대로 둡니다. 7일을 선택하기 전에 활성 upload의 실제 길이를 확인합니다. AWS 문서에 따르면 abort 동작은 tag 기반 필터를 사용할 수 없습니다.

S3는 새로 만들거나 수정한 Lifecycle 전환 구성에 기본 최소 객체 크기를 적용합니다. 128 KB보다 작은 객체는 기본적으로 전환되지 않습니다. 오래된 구성에는 다른 기본값이 있을 수 있으며 명시적인 크기 filter가 문서화된 규칙에 따라 동작을 바꿀 수 있습니다. 작은 객체를 따로 계산합니다. 작은 sidecar 파일 100만 개는 큰 영상 파일 100만 개보다 절감 효과가 훨씬 낮을 수 있습니다. versioning이 활성화되면 current 및 noncurrent 데이터를 따로 확인합니다. noncurrent 보존을 업무 정책에 맞추고 변경 후 복구 가능한 버전이 남아 있는지 확인합니다.

[AWS CLI get-bucket-lifecycle-configuration 참조](https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html)는 설치된 설정을 확인하는 읽기 작업을 설명합니다. 설정된 sandbox profile과 기존 training bucket을 사용합니다.

```bash
aws s3api get-bucket-lifecycle-configuration --bucket studio-archive-training \
  --query 'Rules[].{ID:ID,Status:Status,Prefix:Filter.Prefix,Transitions:Transitions,Abort:AbortIncompleteMultipartUpload}' \
  --output json
```

대상 prefix가 활성 영상에서 제외되어 있고 팀이 보존하려는 데이터에 보존 규칙이 적용되는지 확인합니다. 전환 대상이 된 후 training bucket의 객체 샘플 storage class를 검사합니다. 유효한 설정은 규칙이 있음을 증명하지만 예상 객체가 이미 처리되었음을 보여 주지는 않습니다. 이후 청구서를 비교하기 전에 예상 날짜 경계와 관측된 변경 사항을 티켓에 기록합니다.

## 측정된 사용량으로 block 및 file storage를 적정 크기로 조정합니다

후보 EBS volume의 일반 및 최고 IOPS, throughput, latency, 연결된 인스턴스 한도를 수집합니다. provisioned 성능을 줄이기 전에 측정된 요구 사항에 gp3가 맞는지 검토합니다. volume type 변경은 latency에 영향을 줄 수 있으므로 테스트 환경에서 workload를 확인합니다. 지원되는 조건에서 Elastic Volumes는 인스턴스를 교체하지 않고 적격 volume type, 용량 또는 성능을 수정할 수 있습니다. EBS volume 자체를 줄일 수는 없습니다. 사용하지 않는 provisioned 공간은 더 작은 volume으로 마이그레이션하거나 현재 사양에 맞는 호환 adaptive volume type을 검토합니다.

백업은 활성 스토리지와 별도로 계산합니다. 표준 EBS snapshot은 incremental입니다. archive된 snapshot은 archive tier에서 full snapshot으로 변환되며 일반적으로 사용하려면 standard tier로 복원해야 합니다. 거의 복원하지 않는 장기 snapshot을 계속 보존할 incremental snapshot과 비교하고 적용되는 archive 최소 기간을 고려합니다. 대표적인 restore 테스트로 대기 시간을 측정하고 복원된 snapshot에서 임시 volume을 만듭니다. 운영자가 올바른 snapshot을 찾고 데이터를 확인할 수 있을 때까지 복구 정책을 확정하지 않습니다.

:::exam-lens 접근 요구 사항을 충족하는 최저 비용을 선택합니다
요청 및 retrieval 비용, 최소 기간, 복구 기한을 포함합니다. 적격 데이터셋 하나에 Lifecycle 규칙을 맞추고 전환 및 보존 버전을 확인합니다. 활성 EBS 성능을 적정 크기로 조정하고 백업 복구 경로는 별도로 테스트합니다.
:::

## 접근 패턴에 따른 실제 절감액을 측정합니다

첫 검토 달에 대표 cohort를 선택하고 원본 객체 수와 바이트 크기, 전환된 객체, retrieval 요청 및 retrieval 바이트를 기록합니다. 보존 바이트와 처리 요청 수를 기준으로 정규화해 이전 기간과 새 기간을 비교 가능하게 유지합니다. 낮은 스토리지 요율을 최종 결과로 판단하기 전에 청구서의 전환 및 retrieval 비용을 확인합니다.

레코드에 versioning이 적용된 경우 오래된 버전과 current version을 따로 샘플링합니다. 현재 key에 일치하는 filter가 noncurrent 작업을 적용하지 않으면 이전 noncurrent 버전이 계속 누적될 수 있습니다. 검토자가 eligibility 시점을 예상할 수 있도록 각 버전이 noncurrent가 된 날짜를 기록합니다. expiration 변경 전에 데이터 담당자와 허용 보존 기간을 합의합니다. retrieval 테스트가 기한을 넘기면 시간 민감 cohort는 적절한 tier에 남기고 나머지 객체에 대한 모델을 다시 실행합니다.
