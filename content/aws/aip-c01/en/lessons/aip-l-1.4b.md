---
id: aip-l-1.4b
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-1.4]
lang: en
title: "Metadata frameworks and keeping Knowledge Bases current"
summary: "Preparing document and CSV metadata, managing S3 object metadata, syncing data sources, and customizing ingestion with AWS Lambda."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/annotations-overview.html
    title: "Annotating your objects"
    checked: 2026-12-27
    expect: ["1 MiB", "1,000 annotations"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-metadata.html
    title: "Include metadata in a data source to improve knowledge base query"
    checked: 2026-12-06
    expect: ["RECORD_BASED_STRUCTURE_METADATA", "fieldsToInclude"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingMetadata.html
    title: "Working with object metadata"
    checked: 2026-12-06
    expect: ["user-defined metadata", "S3 Metadata"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-data.html
    title: "Turning data into a knowledge base"
    checked: 2026-12-06
    expect: ["direct ingestion", "vector store"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-custom-transformation.html
    title: "Use a custom transformation Lambda function to define how your data is ingested"
    checked: 2026-12-06
    expect: ["customTransformationConfiguration", "chunk-level metadata"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build.html
    title: "Build a knowledge base with vector stores"
    checked: 2026-12-06
    expect: ["Sync your data", "resync the changes"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A real estate portal runs an Amazon Bedrock Knowledge Base over thousands of property listing CSV exports and neighborhood PDF guides stored in Amazon S3. Agents reported that price queries returned sold properties from previous months and could not filter listings by city. Meanwhile, engineering noticed that full ingestion syncs took too long whenever only a few dozen files changed, and custom PDF sections lacked section-level tags for filtering. You need to structure object and document metadata, streamline updates, and inject chunk-level attributes during ingestion.
:::

## What you need to know

### S3 object metadata and S3 Metadata tables

Before documents reach a Knowledge Base, Amazon S3 provides three custom object metadata mechanisms alongside system-defined attributes (`Last-Modified`, `ETag`, `x-amz-version-id`, and encryption headers):

- **User-defined metadata.** Key-value pairs attached during `PUT` or `POST` uploads using the `x-amz-meta-` prefix. Keys are stored in lowercase, user-defined metadata is limited to 2 KB within an 8 KB PUT request header, and values cannot be edited after upload without copying the object. Use `HeadObject` to read metadata without downloading object bodies.
- **Object tags.** Up to 10 mutable key-value pairs per object used to organize files and drive IAM policies, bucket policies, S3 Lifecycle rules, and cost allocation reports.
- **Annotations.** Each object version supports up to 1,000 annotations. Each holds up to 1 MiB of UTF-8 text (such as classification results or AI-generated summaries) that you can attach, list, or delete after upload without modifying the underlying object.

To inventory and query metadata across large buckets, **S3 Metadata** automatically captures system-defined metadata, custom metadata (tags and user-defined headers), and object update/delete event metadata into read-only, managed Apache Iceberg metadata tables in S3 table buckets, queryable through Amazon Athena, Amazon Redshift, and AWS Quick. Enable the annotation table separately to query annotations.

### Knowledge Base metadata files for CSV and unstructured documents

Inside Amazon Bedrock Knowledge Bases, metadata attributes narrow search scope and improve query precision. Knowledge Bases support four metadata data types (`STRING`, `NUMBER`, `BOOLEAN`, `STRING_LIST`) using two file patterns in Amazon S3:

- **Sidecar `.metadata.json` files.** For any unstructured document in an Amazon S3 data source, a companion `.metadata.json` file attaches attributes using the full set of supported data types and supports the `includeForEmbedding` option.
- **CSV metadata configuration (`fileName.csv.metadata.json`).** Instead of splitting a tabular export into thousands of separate text and metadata files, you upload one RFC4180-compliant, UTF-8 encoded CSV (with headers in row 1 and blank rows ignored) alongside a `fileName.csv.metadata.json` file. Inside `documentStructureConfiguration`, set `type` to `RECORD_BASED_STRUCTURE_METADATA` and define `recordBasedStructureMetadata`: `contentFields` specifies the single column to chunk and embed (Knowledge Bases support one content column per CSV), while `metadataFieldsSpecification` selects columns via `fieldsToInclude` or `fieldsToExclude`.

Watch three rules when configuring CSV metadata. First, if you omit both `fieldsToInclude` and `fieldsToExclude`, every non-content column becomes metadata; if you place the same `fieldName` in both lists, Amazon Bedrock throws a validation exception. Second, document-level `metadataAttributes` apply statically to every row in the CSV. Third, all metadata values extracted from CSV columns are stored as `STRING` values rather than `NUMBER` or `BOOLEAN`.

### Data source sync and direct ingestion

Unstructured data sources supported by Bedrock Knowledge Bases include Amazon S3, Confluence, Custom, Google Drive, Microsoft OneDrive, Microsoft SharePoint, and Web Crawler, writing to vector stores such as OpenSearch Serverless, Amazon OpenSearch Service Managed Clusters, Amazon Neptune, Amazon Aurora (RDS), Pinecone, Redis Enterprise Cloud, MongoDB Atlas, and Amazon S3 Vectors. (By contrast, structured data stores such as Amazon Redshift and AWS Glue Data Catalog with AWS Lake Formation convert queries to SQL without vectorizing rows.)

After connecting a data source, running a sync executes ingestion: parsing, chunking, embedding, and writing vectors to the store. Whenever files are added, modified, or deleted in the data source, you must **resync the changes** so stale vectors are updated or removed. However, for supported data sources, Bedrock supports **direct ingestion or deletion of files**, eliminating the need to modify an upstream bucket and run a full sync every time individual documents change.

### Custom transformation Lambda functions

When native parsers or file-level `.metadata.json` files are insufficient, you can inject an AWS Lambda function into ingestion via `vectorIngestionConfiguration.customTransformationConfiguration`. You specify an `intermediateStorage` Amazon S3 location (optionally encrypted with your AWS KMS key) and a `transformationLambdaConfiguration.lambdaArn` with `stepToApply` set to `POST_CHUNKING`.

Two architectural patterns are supported:

- **Custom chunking.** Select the `no chunking` strategy in the Knowledge Base so Bedrock writes parsed files (note that web connectors supply markdown rather than HTML) to the intermediate S3 bucket, invokes your Lambda to split text with custom rules, and reads back the chunked `contentBatches`.
- **Chunk-level metadata enrichment.** Select a native chunking strategy (such as default or fixed-size chunking) so Bedrock pre-chunks documents into the intermediate bucket before calling your Lambda. Your function adds per-chunk attributes in `contentMetadata` inside each `fileContents` entry. Whenever chunk-level metadata keys collide with file-level `fileMetadata`, **chunk-level metadata takes precedence and overwrites file-level metadata**.

## How it works in practice

The real estate team combines a CSV metadata specification for `properties.csv` with a `POST_CHUNKING` Lambda transformation configuration for neighborhood PDFs. Here is the `properties.csv.metadata.json` file that embeds only the `description` column while exposing `city`, `price`, and a static `source` attribute as filterable metadata (excluding `bedrooms`):

```json
{
  "metadataAttributes": {
    "source": "property_listings_2024"
  },
  "documentStructureConfiguration": {
    "type": "RECORD_BASED_STRUCTURE_METADATA",
    "recordBasedStructureMetadata": {
      "contentFields": [
        {
          "fieldName": "description"
        }
      ],
      "metadataFieldsSpecification": {
        "fieldsToInclude": [
          {
            "fieldName": "city"
          },
          {
            "fieldName": "price"
          }
        ]
      }
    }
  }
}
```

For the neighborhood PDF guides, the Knowledge Base ingestion configuration routes post-chunked batches through a custom Lambda function that reads `inputFiles`, attaches section tags to `contentMetadata` in `fileContents`, and returns `outputFiles`:

```json
{
  "vectorIngestionConfiguration": {
    "customTransformationConfiguration": {
      "intermediateStorage": {
        "s3Location": {
          "uri": "s3://amzn-s3-demo-bucket/kb-intermediate/"
        }
      },
      "transformations": [
        {
          "transformationFunction": {
            "transformationLambdaConfiguration": {
              "lambdaArn": "arn:aws:lambda:us-east-1:111122223333:function:kb-chunk-metadata"
            }
          },
          "stepToApply": "POST_CHUNKING"
        }
      ]
    },
    "chunkingConfiguration": {
      "chunkingStrategy": "FIXED_SIZE",
      "fixedSizeChunkingConfiguration": {
        "maxTokens": 300,
        "overlapPercentage": 20
      }
    }
  }
}
```

### Comparing metadata and ingestion customization mechanisms

| Mechanism | Scope | Mutability or behavior | Best use case |
|---|---|---|---|
| S3 user-defined metadata (`x-amz-meta-`) | Object upload header (2 KB max) | Immutable without copying object | Lightweight upload-time file attributes |
| S3 object tags and annotations | Up to 10 tags; 1 MiB UTF-8 annotations | Mutable after upload without copying | Access control, lifecycle, rich AI output payloads |
| Sidecar `.metadata.json` | Single S3 document | Supports `STRING`, `NUMBER`, `BOOLEAN`, `STRING_LIST`, `includeForEmbedding` | Typed metadata on PDFs, HTML, and text files |
| `fileName.csv.metadata.json` | Multi-row CSV file (`RECORD_BASED_STRUCTURE_METADATA`) | One `contentFields` column; column metadata stored as strings | Large tabular listings without thousands of sidecar files |
| Custom transformation Lambda | `POST_CHUNKING` batch via intermediate S3 | Custom chunking (`no chunking`) or chunk-level metadata override | Specialized splits or section-level attributes per chunk |

:::predict A source document file metadata says department is Finance, while the transformation assigns the chunk department as Legal. Which value will a colliding metadata key use?
The chunk-level value takes precedence, so retrieval sees Legal for that key. Correct the transformation or use distinct attributes, then test the resulting filter behavior before users depend on it.
:::

Metadata is useful only when its meaning stays consistent from source through retrieval. Agree on field names, types, and permitted values before generating sidecar files or CSV metadata. A filter for a location or document class can narrow retrieval, but an incorrect attribute can exclude valid evidence or include material that should not match. Test filters against known examples and review both included and excluded results. Maintain a clear owner for source changes and the resync process so users know when updated documents become searchable.

For Lambda transformations, keep the input and output contract explicit and make the transformation repeatable. A retry should not create a different set of chunk attributes for the same source version. Log identifiers and outcomes needed to diagnose a failed batch without copying sensitive document text into operational logs. When chunk-level metadata uses a key that is also present at file level, the documented precedence means the chunk value wins. Use distinct keys where the two meanings differ, or deliberately test the override where one meaning should replace the other. After source edits or deletes, verify that synchronization or direct file operations have updated the indexed representation.

```oca-lab
{
  "id": "aip14b-branch-01",
  "type": "branch",
  "title": "Review the operational decision",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A document changed in S3, but search still returns the prior chunk. What should the owner check?",
      "choices": [
        {
          "label": "Run the required sync or supported direct update, then verify indexed results.",
          "verdict": "best",
          "outcome": "The index is checked after source changes.",
          "explain": "Source edits do not automatically update vectors.",
          "next": "second"
        },
        {
          "label": "Wait for retrieval to notice the change by itself.",
          "verdict": "avoid",
          "outcome": "Search can keep returning stale content.",
          "explain": "Index updates require the documented ingestion operation."
        }
      ]
    },
    "second": {
      "prompt": "A chunk attribute conflicts with a file-level key. How should the team prevent an unintended filter result?",
      "choices": [
        {
          "label": "Assume the file-level value always wins.",
          "verdict": "avoid",
          "outcome": "The resulting filter can use the wrong value.",
          "explain": "Collision precedence is defined for chunk metadata."
        },
        {
          "label": "Use an intentional distinct key or test the chunk override behavior.",
          "verdict": "best",
          "outcome": "The filter meaning is explicit and verified.",
          "explain": "Chunk-level metadata takes precedence on collisions."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Listing the same column in both `fieldsToInclude` and `fieldsToExclude`.** Any overlap between inclusion and exclusion lists causes Amazon Bedrock to throw a validation exception and fail ingestion.
- **Expecting numeric range comparisons on CSV column metadata.** Columns extracted via `RECORD_BASED_STRUCTURE_METADATA` are stored as strings; use sidecar `.metadata.json` files when `NUMBER` or `BOOLEAN` types are required.
- **Trying to update `x-amz-meta-` headers in place.** User-defined S3 metadata is fixed at upload time and requires copying the object, whereas S3 tags and annotations can be modified after upload.
- **Assuming file-level metadata overrides Lambda chunk metadata.** When keys collide during a custom transformation, `contentMetadata` at the chunk level overwrites `fileMetadata`.
- **Forgetting to resync or directly ingest updates.** Modifying source objects in S3 does not update the vector index automatically; run a data source sync or use direct file ingestion/deletion.
:::

:::exam-lens Exam focus
- Know S3 metadata distinctions: immutable `x-amz-meta-` user-defined metadata (2 KB limit), up to 10 object tags, 1 MiB annotations, and S3 Metadata Iceberg tables for analytics queries.
- Know `RECORD_BASED_STRUCTURE_METADATA` rules: RFC4180 UTF-8 CSV with header row, single `contentFields` column, `fieldsToInclude` versus `fieldsToExclude` conflict behavior, and string storage for CSV metadata columns.
- Know when to use direct file ingestion/deletion versus full data source syncs to keep vector stores current.
- Know the two `customTransformationConfiguration` (`POST_CHUNKING`) Lambda patterns: custom chunking with `no chunking` versus chunk-level `contentMetadata` enrichment with native chunking.
:::

## Summary

- Amazon S3 provides `x-amz-meta-` user-defined headers, mutable object tags, 1 MiB UTF-8 annotations, and S3 Metadata Iceberg tables to organize and discover source files.
- Bedrock Knowledge Bases attach filterable metadata using sidecar `.metadata.json` files (supporting four typed formats) or `fileName.csv.metadata.json` (`RECORD_BASED_STRUCTURE_METADATA`) for single-content-column CSVs.
- Keep vector stores accurate by syncing data source additions, modifications, and deletions, or by using direct file ingestion and deletion on supported sources.
- A `POST_CHUNKING` custom transformation Lambda with intermediate S3 storage enables custom document splitting or per-chunk metadata that overrides file-level attributes.
