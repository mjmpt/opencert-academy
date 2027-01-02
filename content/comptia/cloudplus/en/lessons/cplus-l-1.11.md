---
id: cplus-l-1.11
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-1.11]
lang: en
title: "Machine learning and IoT services and the job each one does"
summary: "Maps prebuilt AI features to the narrow question each one answers, shows what a vision API returns and where review belongs, and follows an IoT reading from sensor through gateway and broker to storage."
origin: ai-draft
sources:
  - url: https://www.nist.gov/itl/ai-risk-management-framework
    title: "AI Risk Management Framework (NIST)"
    checked: 2027-01-02
    expect:
      - "revises the guidelines in response to the july 2025"
      - "a set of guidelines for voluntary use"
  - url: https://docs.aws.amazon.com/iot/latest/developerguide/what-is-aws-iot.html
    title: "What is AWS IoT (AWS)"
    checked: 2027-01-02
    expect:
      - "the cloud services that connect your iot devices"
      - "publish and subscribe to messages"
  - url: https://docs.aws.amazon.com/rekognition/latest/dg/what-is.html
    title: "What is Amazon Rekognition (AWS)"
    checked: 2027-01-02
    expect:
      - "detect objects, text, unsafe content"
      - "any image or video file that's stored in amazon s3"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Hollowbrook Dairy cold chain

Hollowbrook Dairy ships milk in tankers fitted with temperature sensors. Drivers currently record readings on paper, and a customer complaint about a warm load takes three days to investigate because nobody can say which tanker, which route, or which hour. The operations manager wants live alerts, a searchable history, and a way to read the printed batch codes from delivery notes without retyping them. She has a budget for cloud services and no data science team.

:::

## Prebuilt AI services answer one narrow question

A cloud provider's AI services are usually APIs, not models you train. You send an input, such as an image, a block of text, or an audio file, and you receive a structured answer: a label, a transcription, a translated string, a score. The categories in the objective map to those APIs: text recognition returns text found in an image, text translation returns the same text in another language, visual recognition returns objects and scenes, sentiment analysis returns a polarity, voice to text returns a transcript, text to voice returns audio, and generative AI returns generated text or media.

The practical consequence is that the work moves from model building to integration and review. Nobody on Hollowbrook's staff trains a model. Someone connects a camera or a document scanner to an API, stores the result, and decides what happens when the answer is wrong.

## Vision APIs: what Rekognition returns

Amazon Rekognition is a managed service that analyses still images and video. Its API accepts an image or video, including files already stored in Amazon S3, and returns features the caller asked for: object, scene and concept detection, text detection for printed and handwritten text, unsafe content labels, facial analysis, face comparison, and custom labels for objects specific to a business. The content moderation response returns detected labels with confidence scores, which allows a threshold to be set per category.

| Capability | Input | Output the caller uses |
|---|---|---|
| Text detection | Photo of a printed label | Recognized strings and their positions |
| Object and scene labels | Image or video frame | Labels with confidence scores |
| Unsafe content | User uploaded image | Content labels and scores |
| Face comparison | Two face images | Similarity score and match decision |
| Custom labels | Images of a product | Business specific classes |

For the dairy, text detection reads batch codes from delivery notes, and custom labels could classify damage in photos of returned crates. Both are calls to an API, and both produce a confidence score that a person or a rule must act on.

## Where the human review sits

An API answer is a probability, not a fact. A text detection call can return a misread digit, a sentiment score can misread sarcasm, and a moderation label can be wrong in both directions. A production design needs three things: a confidence threshold, a queue for the cases below it, and a record of what the model returned for each input so a complaint can be investigated later.

Governance is part of the design, not paperwork after it. NIST publishes a voluntary AI risk management framework, first released in 2023, that asks organizations to treat trustworthiness as a goal from the first design sketch through development, deployment and evaluation. The framework is being revised: NIST released a draft update in December 2026 and is taking public comments until February 8, 2027. For a small team the practical version is short: write down what the service is used for, what data it sees, who reviews a low confidence result, and how a wrong answer is corrected. If a model will make a decision about a person, such as a face match at a gate, that record is what an auditor will ask for.

## IoT is a chain from sensor to cloud

An IoT solution is a chain, and each link has a job. A sensor measures something: temperature, vibration, position, flow. A gateway collects readings from one or more sensors, often over a short range radio link, buffers them when the uplink drops, and forwards them to the cloud. The cloud side receives the messages, routes them, stores them, and triggers actions.

AWS IoT Core is the managed service in that picture. It connects devices to other devices and to other AWS services, and it runs a message broker that supports publish and subscribe over MQTT and MQTT over WebSockets Secure. Devices can also publish over HTTPS. For low power long range devices, AWS IoT Core for LoRaWAN connects and manages LoRaWAN devices and gateways and replaces the need to run a LoRaWAN network server. Device SDKs let a device send and receive messages without hand-building the protocol.

```text
topic:  dairy/tanker-12/temperature
payload: {"ts": "2027-01-02T05:10:00Z", "c": 3.8, "battery": 91}
rule:   if c > 6.0 for 10 minutes, publish to the operations alert topic
```

The topic is the routing key. A broker delivers a message to every subscriber that matches the topic, which is what lets an alerting rule, a historian, and a dashboard all receive the same reading without the device knowing about any of them.

## Choosing a protocol for the device and the link

The protocol follows the constraint. A sensor on a battery with a low bandwidth radio needs a small message and long sleep periods. A gateway with mains power and a cellular uplink can afford TLS and larger payloads.

| Protocol | Pattern | Strength | Constraint |
|---|---|---|---|
| MQTT | Publish and subscribe over TCP | Small messages, many subscribers | Needs a persistent connection |
| MQTT over WSS | Publish and subscribe over WebSocket | Traverses proxies and firewalls | More overhead than plain MQTT |
| HTTPS | Request and response | Familiar tooling, stateless | Device must poll or push per request |
| LoRaWAN | Long range, low power radio | Years of battery, kilometres of range | Very small payloads, low message rate |

Two design choices follow. First, do not send raw high frequency readings to the cloud if the gateway can aggregate them; a gateway that reports one summary per minute costs less and is easier to store. Second, keep the device credential separate from the application credential. A compromised sensor should be able to publish its own topic and nothing else.

## Placing a service in an architecture

The dairy's design now has four parts. Sensors publish temperature to a topic. A rule watches the topic and raises an alert when a reading crosses the threshold for a set time. A second rule sends delivery note images to Rekognition for text detection and writes the batch code beside the shipment record. A person reviews alerts and any detection below the confidence threshold.

That division is the point of the objective. AI services handle perception, transcription and language; IoT services handle device identity, message transport and routing; ordinary compute and storage hold the results and run the rules. When a requirement arrives, decide which of those three jobs it is. A requirement to read text from a photo is a perception job. A requirement to collect a reading from a moving truck is a transport job. A requirement to keep a year of readings is a storage job.

:::exam-lens Perception, transport and record keeping

Objective 1.11 covers placing a modern service in a solution. Use one rule: name the job the service does. Reading text, labels, faces or speech from media is a prebuilt AI API; moving a measurement from a device to the cloud is an IoT service with a broker and a protocol; storing and querying the result is ordinary storage. The common wrong turn is choosing a vision API for a job that only needs a translation or a transcription call, or assuming a device connects with a database driver. A second wrong turn is treating a confidence score as a decision: the score needs a threshold and a review path before anything acts on it.

:::
