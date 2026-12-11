---
exam: gcp-pde
lang: en
level: Professional
summary: "Professional Data Engineer: design secure and reliable data systems, ingest and process data at scale, store it in warehouses and lakes, prepare it for analysis and AI, and operate it cost effectively."
audience: "For data engineers who design and run pipelines on Google Cloud and want to prove those skills against the Professional Data Engineer exam guide."
goal: "Build production data pipelines and platforms on Google Cloud that meet security, reliability, freshness, and cost requirements, from migration and ingestion through storage, analysis, and operations."
topics: ["Designing data processing systems for security, reliability, flexibility and migration", "Ingesting and processing data with batch, streaming and hybrid pipelines", "Storing data in warehouses, lakes and platforms", "Preparing data for visualization, AI and sharing", "Maintaining and automating data workloads"]
origin: ai-draft
status: draft
sources:
  - url: https://cloud.google.com/learn/certification/data-engineer
    title: "Professional Data Engineer certification (Google Cloud)"
    checked: 2026-12-10
    expect: ["Professional Data Engineer"]
---
40 lessons cover all 19 objectives across the five Professional Data Engineer sections: Designing data processing systems (about 22 percent), Ingesting and processing the data (about 25 percent), Storing the data (about 20 percent), Preparing and using data for analysis (about 15 percent), and Maintaining and automating data workloads (about 18 percent). Broad objectives carry split lessons on their own subtopics, so security, pipeline building, storage selection, warehouse design, and operations each get several lessons rather than one crowded overview. Expect production scenarios rather than product tours: a payroll pipeline that must prove who read a dataset, a streaming counter that must stay correct under late phone events, a warehouse bill that doubles from full history scans, and a processor outage that must degrade honestly before a finance close. Worked examples use gcloud commands, BigQuery SQL, and short pipeline sketches you can adapt in a trial project. The practice pool holds 80 scenario questions, so a full length simulation never repeats. Google publishes no passing score for this exam, so the practice result uses an estimated mark. The standard exam runs 40 to 50 questions in 120 minutes.
