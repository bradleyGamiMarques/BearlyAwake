# 🐻 BearlyAwake
![Go](https://img.shields.io/badge/Go-00ADD8?logo=Go&logoColor=white&style=for-the-badge)
![React](https://img.shields.io/badge/-ReactJs-61DAFB?logo=react&logoColor=white&style=for-the-badge)
![Yarn](https://img.shields.io/badge/yarn-%232C8EBB.svg?style=for-the-badge&logo=yarn&logoColor=white)
![Next.js](https://img.shields.io/badge/next.js-000000?style=for-the-badge&logo=nextdotjs&logoColor=white)
![Node.js](https://img.shields.io/badge/node.js-339933?style=for-the-badge&logo=Node.js&logoColor=white)


## 🌟 Highlights
- BearlyAwake is the centralized lockscreen branding platform for your Windows and VDI fleet.

## 🔥✍🏾 Authors

### Bradley Andrew Marques

## 🏛️ Project Architecture
```mermaid
flowchart LR
  %% ========= Presentation Layer =========
  subgraph Presentation["Presentation Layer (Marketing + Portal)"]
    Browser["User Browser"]
    R53["Route 53"]
    WAF["AWS WAF"]
    CFApp["CloudFront (app.yourdomain.com)"]
    S3App["S3 (Next.js static site)"]

    Browser --> R53 --> WAF --> CFApp --> S3App
  end

  %% ========= Control Plane =========
  subgraph ControlPlane["Control Plane"]
    Auth["Auth / IdP (Cognito / SSO)"]
    API["Control API (REST / GraphQL)"]
    WS["WebSocket Hub"]
    Campaign["Campaign Service"]
    Rules["Rules Engine"]
    Dyno["DynamoDB (Tenants, Campaigns, Jobs, Devices, Jobs)"]
    Bus["Event Bus (Kinesis / EventBridge)"]
  end

  %% ========= Data Plane =========
  subgraph DataPlane["Data Plane (Assets)"]
    S3Assets["S3 Asset Buckets"]
    CFImg["CloudFront (Image CDN)"]
    LambdaImg["Lambda (Image processor / variant generator)"]
    Rekog["Amazon Rekognition (moderation)"]
  end

  %% ========= Push Plane =========
  subgraph PushPlane["Push Plane"]
    Push["gRPC Push Server"]
    JobState["Job State Store (DynamoDB Jobs)"]
  end

  %% ========= Endpoints / Agents =========
  subgraph Endpoints["Endpoints"]
    WinAgent["Windows Agent (Lockscreen Client)"]
  end

  %% ========= Flows =========

  %% Browser talks to control plane through the app
  Browser --> API
  Browser -. "WSS" .-> WS

  %% Control plane internals
  API --> Auth
  API --> Campaign
  API --> Rules
  Campaign --> Dyno
  Rules --> Dyno

  %% Control plane -> data plane
  API -->|"Upload metadata / link"| S3Assets

  %% Data plane processing
  S3Assets --> LambdaImg
  LambdaImg --> Rekog
  LambdaImg -->|"Store variants / metadata"| S3Assets
  S3Assets --> CFImg

  %% Control plane -> push plane
  Campaign -->|"campaign_launched events"| Bus
  Bus --> Push

  %% Push plane <-> agents
  Push -->|"Push instructions (which lockscreen to show)"| WinAgent
  WinAgent -->|"ACKs + status"| Push

  %% Job state & UI feedback
  Push --> JobState
  JobState -->|"Job progress for UI / WebSocket"| WS
```


## 🏃🏾‍♂️Getting Started

1. Clone the repository to your development machine.
2. In the root of the project directory run `yarn dev:web` to start the dev server for the marketing site and the client portal.
