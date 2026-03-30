# Pulumi AWS Mastery Lab Guide
### From Zero to Expert — Complete Hands-On Curriculum

---

> **How to use this guide:** Work through each phase sequentially. Every lab has prerequisites, objectives, and step-by-step instructions. Do not skip labs — later ones build on earlier ones. All examples use **TypeScript** (the most powerful Pulumi SDK), but the concepts apply to Python, Go, and .NET equally.

---

## Prerequisites Before Starting

- AWS account (free tier works for most labs)
- Node.js 18+ installed
- AWS CLI installed and configured (`aws configure`)
- Basic familiarity with any programming language
- A code editor (VS Code recommended with the Pulumi extension)

---

# PHASE 1 — FOUNDATIONS
## Labs 1–6: The Pulumi Mental Model

---

## Lab 1: Installation, Setup & Your First Resource

**Objective:** Install Pulumi, understand the CLI, create your very first AWS resource programmatically.

**Time estimate:** 45 minutes

### Step 1 — Install Pulumi

```bash
# macOS
brew install pulumi/tap/pulumi

# Linux
curl -fsSL https://get.pulumi.com | sh

# Windows (PowerShell)
winget install pulumi

# Verify
pulumi version
```

### Step 2 — Configure AWS credentials

```bash
aws configure
# Enter: AWS Access Key ID, Secret Access Key, Region (us-east-1), Output format (json)

# Verify
aws sts get-caller-identity
```

### Step 3 — Create your first Pulumi project

```bash
mkdir pulumi-aws-labs && cd pulumi-aws-labs
mkdir lab-01 && cd lab-01

pulumi new aws-typescript
# Answer prompts:
#   Project name: lab-01-first-resource
#   Project description: My first Pulumi program
#   Stack name: dev
#   AWS region: us-east-1
```

### Step 4 — Understand the generated files

```
lab-01/
├── Pulumi.yaml          # Project metadata
├── Pulumi.dev.yaml      # Stack-specific config
├── index.ts             # Your infrastructure code
├── package.json         # Node.js dependencies
└── tsconfig.json        # TypeScript config
```

Open `Pulumi.yaml` and understand each field:

```yaml
name: lab-01-first-resource
description: My first Pulumi program
runtime: nodejs
config:
  pulumi:tags:
    value:
      pulumi:template: aws-typescript
```

### Step 5 — Write your first resource

Replace `index.ts` completely:

```typescript
import * as pulumi from "@pulumi/pulumi";
import * as aws from "@pulumi/aws";

// Create an S3 bucket — the "Hello World" of cloud infrastructure
const myBucket = new aws.s3.BucketV2("my-first-bucket", {
    // Tags help identify resources in AWS console
    tags: {
        Environment: "dev",
        ManagedBy: "pulumi",
        Lab: "01",
    },
});

// Export the bucket's name and ARN as stack outputs
// These are printed after `pulumi up` and queryable with `pulumi stack output`
export const bucketName = myBucket.bucket;
export const bucketArn = myBucket.arn;
```

### Step 6 — Preview and deploy

```bash
# ALWAYS preview before deploying — this is your plan review
pulumi preview

# Deploy the actual resources
pulumi up

# Review the plan shown, type "yes" to confirm
```

### Step 7 — Inspect the results

```bash
# See your stack outputs
pulumi stack output

# See full stack info
pulumi stack

# See the resources in your stack
pulumi stack --show-urns

# Verify in AWS
aws s3 ls | grep my-first-bucket
```

### Step 8 — Modify and update

Add a versioning configuration to the bucket:

```typescript
import * as pulumi from "@pulumi/pulumi";
import * as aws from "@pulumi/aws";

const myBucket = new aws.s3.BucketV2("my-first-bucket", {
    tags: {
        Environment: "dev",
        ManagedBy: "pulumi",
        Lab: "01",
    },
});

// Add versioning as a separate resource (AWS best practice)
const versioning = new aws.s3.BucketVersioningV2("my-first-bucket-versioning", {
    bucket: myBucket.bucket,
    versioningConfiguration: {
        status: "Enabled",
    },
});

export const bucketName = myBucket.bucket;
export const bucketArn = myBucket.arn;
```

```bash
pulumi preview   # Notice: 1 resource to create, 0 to update, 0 to delete
pulumi up
```

### Step 9 — Clean up

```bash
pulumi destroy   # Destroys all resources in the stack
pulumi stack rm dev   # Removes the stack entirely (optional)
```

### Lab 1 — Key Concepts Learned
- Pulumi projects and stacks
- The `pulumi preview` → `pulumi up` workflow
- Stack outputs with `export`
- Resource lifecycle (create, update, destroy)

---

## Lab 2: Understanding Pulumi State & The Stack File

**Objective:** Master how Pulumi tracks state, understand the difference between managed and self-managed backends, and learn to inspect and manipulate state.

**Time estimate:** 60 minutes

### Concept: What is Pulumi State?

Pulumi state is a JSON file that records every resource Pulumi manages. It is the source of truth for what exists. When you run `pulumi up`, Pulumi diffs desired state (your code) against actual state (this file) to compute a plan.

### Step 1 — Examine your state

```bash
cd lab-01   # Reuse lab-01

# Export the current state to a file
pulumi stack export > stack-state.json

# Inspect it
cat stack-state.json | python3 -m json.tool | head -80
```

You'll see:
```json
{
  "version": 3,
  "deployment": {
    "manifest": {...},
    "resources": [
      {
        "urn": "urn:pulumi:dev::lab-01::pulumi:pulumi:Stack::lab-01-dev",
        "type": "pulumi:pulumi:Stack",
        ...
      },
      {
        "urn": "urn:pulumi:dev::lab-01::aws:s3/bucketV2:BucketV2::my-first-bucket",
        "type": "aws:s3/bucketV2:BucketV2",
        "inputs": { "tags": { "Environment": "dev" } },
        "outputs": { "bucket": "my-first-bucket-abc123", "arn": "arn:aws:s3:::..." }
      }
    ]
  }
}
```

### Step 2 — Understand backends

By default, Pulumi stores state in the **Pulumi Cloud** (app.pulumi.com). For self-managed state:

```bash
# Option A: Use local filesystem (good for learning)
pulumi login --local

# Option B: Use S3 as a backend (production pattern)
# First create a bucket manually or via CLI:
aws s3 mb s3://my-pulumi-state-bucket-unique-name

pulumi login s3://my-pulumi-state-bucket-unique-name

# Option C: Use Pulumi Cloud (default, recommended for teams)
pulumi login
```

### Step 3 — Create a new project with S3 backend

```bash
mkdir lab-02-state && cd lab-02-state

# Login to S3 backend
export PULUMI_BACKEND_URL=s3://my-pulumi-state-bucket-unique-name

pulumi new aws-typescript --name lab-02-state

# Now state is stored in S3!
```

### Step 4 — State manipulation commands

```bash
# List resources in state
pulumi stack --show-urns

# Import an existing AWS resource into Pulumi management
# (Common when adopting Pulumi for existing infrastructure)
# pulumi import aws:s3/bucketV2:BucketV2 my-imported-bucket <existing-bucket-name>

# Move a resource to a different stack
# pulumi state move --source <stack-a> --dest <stack-b> <urn>

# Delete a resource from state WITHOUT destroying it in AWS
# (Use when AWS resource already deleted but Pulumi doesn't know)
# pulumi state delete <urn>

# Refresh state (re-sync state file with actual AWS resources)
pulumi refresh
```

### Step 5 — The refresh workflow

Simulate what happens when someone manually changes a resource in AWS:

```bash
# First, deploy something
cat > index.ts << 'EOF'
import * as aws from "@pulumi/aws";
const bucket = new aws.s3.BucketV2("state-test-bucket", {
    tags: { Lab: "02" }
});
export const name = bucket.bucket;
EOF

pulumi up -y

# Get the bucket name
BUCKET=$(pulumi stack output name)

# Now manually change a tag in AWS (outside Pulumi)
aws s3api put-bucket-tagging --bucket $BUCKET \
    --tagging 'TagSet=[{Key=Manual,Value=change}]'

# Pulumi doesn't know about this — run refresh to sync
pulumi refresh

# Now preview to see what Pulumi wants to revert
pulumi preview
```

### Lab 2 — Key Concepts Learned
- State file structure and URNs
- Pulumi Cloud vs S3 vs local backends
- `pulumi refresh` for drift detection
- State manipulation commands

---

## Lab 3: Stacks, Configuration & Secrets

**Objective:** Use multiple stacks for environments (dev/staging/prod), configure stacks differently, and manage secrets securely.

**Time estimate:** 75 minutes

### Concept: Stacks as Environments

A stack is an isolated deployment of a Pulumi program. The same code can be deployed to `dev`, `staging`, and `prod` stacks with different configurations.

### Step 1 — Create a multi-stack project

```bash
mkdir lab-03-stacks && cd lab-03-stacks
pulumi new aws-typescript --name lab-03-stacks --stack dev
```

### Step 2 — Write configuration-driven infrastructure

```typescript
// index.ts
import * as pulumi from "@pulumi/pulumi";
import * as aws from "@pulumi/aws";

// Get the current stack name — this is available everywhere
const stack = pulumi.getStack();
const project = pulumi.getProject();

// Config object reads from Pulumi.<stack>.yaml
const config = new pulumi.Config();

// Read config values with defaults
const instanceType = config.get("instanceType") || "t3.micro";
const minSize = config.getNumber("minSize") || 1;
const maxSize = config.getNumber("maxSize") || 2;
const enableDeletion = config.getBoolean("enableDeletion") ?? true;

// Read a secret (stored encrypted in stack config)
const dbPassword = config.requireSecret("dbPassword");

// Create resources with stack-specific naming
const bucket = new aws.s3.BucketV2(`${project}-${stack}`, {
    // Allow deletion only if configured (protect prod)
    forceDestroy: enableDeletion,
    tags: {
        Stack: stack,
        Project: project,
        ManagedBy: "pulumi",
    },
});

// Conditional resources based on stack
if (stack === "prod") {
    const versioning = new aws.s3.BucketVersioningV2(`${project}-${stack}-versioning`, {
        bucket: bucket.bucket,
        versioningConfiguration: { status: "Enabled" },
    });
}

export const bucketName = bucket.bucket;
export const stackName = stack;
export const instanceTypeUsed = instanceType;
```

### Step 3 — Configure the dev stack

```bash
# Set config values for dev
pulumi config set instanceType t3.micro
pulumi config set minSize 1
pulumi config set maxSize 2
pulumi config set enableDeletion true

# Set a SECRET — this is encrypted in the state file
pulumi config set --secret dbPassword SuperSecretDev123!

# View the config (secrets show as [secret])
pulumi config

# View Pulumi.dev.yaml — note the encrypted secret
cat Pulumi.dev.yaml
```

### Step 4 — Create a staging stack

```bash
# Create staging stack
pulumi stack init staging

# Set different config for staging
pulumi config set instanceType t3.small --stack staging
pulumi config set minSize 2 --stack staging
pulumi config set maxSize 4 --stack staging
pulumi config set enableDeletion true --stack staging
pulumi config set --secret dbPassword SuperSecretStaging456! --stack staging

# Deploy to staging
pulumi up --stack staging
```

### Step 5 — Create a prod stack with protection

```bash
pulumi stack init prod

pulumi config set instanceType t3.large --stack prod
pulumi config set minSize 3 --stack prod
pulumi config set maxSize 10 --stack prod
pulumi config set enableDeletion false --stack prod
pulumi config set --secret dbPassword SuperSecretProd789! --stack prod

pulumi up --stack prod
```

### Step 6 — Switch between stacks

```bash
# List all stacks
pulumi stack ls

# Select a stack
pulumi stack select dev

# Show current stack
pulumi stack

# Run a command against a specific stack without switching
pulumi stack output --stack prod
pulumi up --stack staging
```

### Step 7 — Secret encryption providers

```bash
# Default: Pulumi Cloud manages encryption keys
# For self-managed, use AWS KMS:
pulumi stack init prod-kms \
    --secrets-provider="awskms://alias/my-pulumi-key?region=us-east-1"

# Or use a passphrase (CI/CD environments)
PULUMI_CONFIG_PASSPHRASE=mypassphrase pulumi stack init prod-passphrase \
    --secrets-provider=passphrase
```

### Lab 3 — Key Concepts Learned
- Multiple stacks for environment isolation
- `pulumi.Config` with typed getters
- Secrets encryption and management
- Stack selection and management commands

---

## Lab 4: Inputs, Outputs & the Dependency Graph

**Objective:** Master Pulumi's Output<T> type, understand implicit dependencies, and build resources that correctly depend on each other.

**Time estimate:** 90 minutes

### Concept: The Output Type

In Pulumi, resource properties return `Output<T>` — a promise-like wrapper that resolves after the resource is created. This is how Pulumi builds a dependency graph.

```
Resource A (creates) → Output<string> → Resource B uses it → B depends on A
```

### Step 1 — Set up the lab

```bash
mkdir lab-04-outputs && cd lab-04-outputs
pulumi new aws-typescript --name lab-04-outputs
```

### Step 2 — Working with Outputs

```typescript
import * as pulumi from "@pulumi/pulumi";
import * as aws from "@pulumi/aws";

// Create a VPC — outputs are Output<T>, not plain strings
const vpc = new aws.ec2.Vpc("lab-vpc", {
    cidrBlock: "10.0.0.0/16",
    enableDnsHostnames: true,
    enableDnsSupport: true,
    tags: { Name: "lab-vpc" },
});

// vpc.id is Output<string>, NOT a plain string
// You CANNOT do: console.log(vpc.id)  ← This prints [Output<string>]
// You MUST use .apply() to work with the value inside

// WRONG: This won't work as expected
// const badName = "subnet-in-" + vpc.id;  // Results in "subnet-in-[Output]"

// CORRECT: Use pulumi.interpolate for string concatenation
const subnetName = pulumi.interpolate`subnet-in-${vpc.id}`;

// CORRECT: Use .apply() for transformations
const vpcDescription = vpc.id.apply(id => `VPC with ID: ${id}`);

// Create a subnet using the vpc.id (Output<string>)
// Pulumi automatically tracks this dependency
const subnet = new aws.ec2.Subnet("lab-subnet", {
    vpcId: vpc.id,   // Pulumi sees vpc.id → creates dependency edge
    cidrBlock: "10.0.1.0/24",
    availabilityZone: "us-east-1a",
    tags: { Name: "lab-subnet" },
});

// Output transformation with .apply()
const subnetInfo = pulumi.all([subnet.id, subnet.cidrBlock]).apply(([id, cidr]) => ({
    subnetId: id,
    cidrBlock: cidr,
    summary: `Subnet ${id} has CIDR ${cidr}`,
}));

export const vpcId = vpc.id;
export const subnetId = subnet.id;
// Exporting the transformed object
export const subnetSummary = subnetInfo.apply(info => info.summary);
```

### Step 3 — Intermediate chaining

```typescript
// Fetch data about an existing resource using a "data source" (get*)
const currentRegion = aws.getRegionOutput();
const currentCaller = aws.getCallerIdentityOutput();

// Build an ARN from outputs
const bucketArn = pulumi.all([currentRegion.name, currentCaller.accountId])
    .apply(([region, accountId]) =>
        `arn:aws:s3:::my-bucket-${region}-${accountId}`
    );

// Use an output in a conditional
const environment = new pulumi.Config().get("environment") || "dev";
const isProd = environment === "prod";

// pulumi.output() wraps any value (including conditionals) into an Output
const replicationCount = pulumi.output(isProd ? 3 : 1);
```

### Step 4 — Explicit dependencies with `dependsOn`

Sometimes Pulumi can't infer a dependency (e.g., a resource depends on another through a side effect, not a property reference):

```typescript
// Create an S3 bucket
const logBucket = new aws.s3.BucketV2("log-bucket", {});

// Create a bucket policy
const bucketPolicy = new aws.s3.BucketPolicy("log-bucket-policy", {
    bucket: logBucket.bucket,
    policy: logBucket.arn.apply(arn => JSON.stringify({
        Version: "2012-10-17",
        Statement: [{
            Effect: "Allow",
            Principal: { Service: "delivery.logs.amazonaws.com" },
            Action: "s3:PutObject",
            Resource: `${arn}/*`,
        }],
    })),
});

// This resource has no direct reference to bucketPolicy, but must be created after it
// Use dependsOn to express this explicit dependency
const anotherBucket = new aws.s3.BucketV2("another-bucket", {
    loggings: [{
        targetBucket: logBucket.bucket,
    }],
}, {
    dependsOn: [bucketPolicy],  // ResourceOptions — second argument to every resource
});
```

### Step 5 — Resource options

```typescript
// ResourceOptions (second argument to every `new Resource(...)`)
const protectedBucket = new aws.s3.BucketV2("important-data", {}, {
    protect: true,            // Prevents accidental deletion via pulumi destroy
    retainOnDelete: true,     // Keeps the AWS resource when Pulumi deletes it from state
    ignoreChanges: ["tags"],  // Ignore tag changes (e.g., AWS auto-adds tags)
    parent: vpc,              // Sets display hierarchy in pulumi up output
    provider: new aws.Provider("custom-provider", { region: "eu-west-1" }), // Different region
    transformations: [(args) => {
        // Modify resource args programmatically
        return { props: args.props, opts: args.opts };
    }],
});

// aliases — used when renaming a resource to avoid destroy+create
const renamedBucket = new aws.s3.BucketV2("new-name", {}, {
    aliases: [{ name: "old-name" }],  // Pulumi will match old-name → new-name
});
```

### Step 6 — Visualize the dependency graph

```bash
pulumi preview --json | python3 -c "
import json, sys
data = json.load(sys.stdin)
for step in data.get('steps', []):
    urn = step.get('urn', '')
    op = step.get('op', '')
    deps = step.get('dependencies', [])
    if deps:
        print(f'{op}: {urn.split(\"::\")[-1]}')
        for d in deps:
            print(f'  └─ depends on: {d.split(\"::\")[-1]}')
"
```

### Lab 4 — Key Concepts Learned
- `Output<T>` and how to work with it
- `.apply()` and `pulumi.all()`
- `pulumi.interpolate` for string templating
- Explicit dependencies with `dependsOn`
- Resource options (protect, ignoreChanges, aliases)

---

## Lab 5: Component Resources — Reusable Abstractions

**Objective:** Build reusable infrastructure components using `ComponentResource`, the Pulumi equivalent of modules/classes.

**Time estimate:** 90 minutes

### Concept: ComponentResource

A `ComponentResource` is a logical grouping of resources. It appears as a single resource in the Pulumi UI but manages multiple child resources. This is how you build reusable building blocks.

### Step 1 — Set up

```bash
mkdir lab-05-components && cd lab-05-components
pulumi new aws-typescript --name lab-05-components
```

### Step 2 — Create an S3 website component

```typescript
// components/s3-website.ts
import * as pulumi from "@pulumi/pulumi";
import * as aws from "@pulumi/aws";

export interface S3WebsiteArgs {
    indexDocument?: string;
    errorDocument?: string;
    tags?: { [key: string]: string };
}

export class S3Website extends pulumi.ComponentResource {
    public readonly bucket: aws.s3.BucketV2;
    public readonly websiteUrl: pulumi.Output<string>;
    public readonly bucketName: pulumi.Output<string>;

    constructor(
        name: string,
        args: S3WebsiteArgs = {},
        opts?: pulumi.ComponentResourceOptions
    ) {
        // Register this component with Pulumi's resource graph
        // The type string follows: <package>:<module>:<TypeName>
        super("lab05:components:S3Website", name, {}, opts);

        // All child resources pass `parent: this` so they appear nested
        const childOpts = { parent: this };

        // The bucket
        this.bucket = new aws.s3.BucketV2(`${name}-bucket`, {
            tags: {
                Component: "S3Website",
                ...args.tags,
            },
        }, childOpts);

        // Disable public access block (required for website hosting)
        const publicAccessBlock = new aws.s3.BucketPublicAccessBlock(
            `${name}-public-access`,
            {
                bucket: this.bucket.bucket,
                blockPublicAcls: false,
                blockPublicPolicy: false,
                ignorePublicAcls: false,
                restrictPublicBuckets: false,
            },
            childOpts
        );

        // Website configuration
        const websiteConfig = new aws.s3.BucketWebsiteConfigurationV2(
            `${name}-website-config`,
            {
                bucket: this.bucket.bucket,
                indexDocument: {
                    suffix: args.indexDocument || "index.html",
                },
                errorDocument: {
                    key: args.errorDocument || "error.html",
                },
            },
            { ...childOpts, dependsOn: [publicAccessBlock] }
        );

        // Public read policy
        const bucketPolicy = new aws.s3.BucketPolicy(
            `${name}-policy`,
            {
                bucket: this.bucket.bucket,
                policy: this.bucket.arn.apply(arn =>
                    JSON.stringify({
                        Version: "2012-10-17",
                        Statement: [{
                            Effect: "Allow",
                            Principal: "*",
                            Action: "s3:GetObject",
                            Resource: `${arn}/*`,
                        }],
                    })
                ),
            },
            { ...childOpts, dependsOn: [publicAccessBlock] }
        );

        // Compute the website URL
        this.websiteUrl = websiteConfig.websiteEndpoint.apply(
            endpoint => `http://${endpoint}`
        );
        this.bucketName = this.bucket.bucket;

        // Register outputs on the component so they appear in `pulumi stack`
        this.registerOutputs({
            websiteUrl: this.websiteUrl,
            bucketName: this.bucketName,
        });
    }
}
```

### Step 3 — Create a VPC component

```typescript
// components/vpc.ts
import * as pulumi from "@pulumi/pulumi";
import * as aws from "@pulumi/aws";

export interface VpcArgs {
    cidrBlock?: string;
    numberOfAzs?: number;
    enableNatGateway?: boolean;
    tags?: { [key: string]: string };
}

export class Vpc extends pulumi.ComponentResource {
    public readonly vpcId: pulumi.Output<string>;
    public readonly publicSubnetIds: pulumi.Output<string>[];
    public readonly privateSubnetIds: pulumi.Output<string>[];
    public readonly internetGatewayId: pulumi.Output<string>;

    constructor(name: string, args: VpcArgs = {}, opts?: pulumi.ComponentResourceOptions) {
        super("lab05:components:Vpc", name, {}, opts);

        const childOpts = { parent: this };
        const cidrBlock = args.cidrBlock || "10.0.0.0/16";
        const numberOfAzs = args.numberOfAzs || 2;

        // VPC
        const vpc = new aws.ec2.Vpc(`${name}-vpc`, {
            cidrBlock,
            enableDnsHostnames: true,
            enableDnsSupport: true,
            tags: { Name: `${name}-vpc`, ...args.tags },
        }, childOpts);

        this.vpcId = vpc.id;

        // Internet Gateway
        const igw = new aws.ec2.InternetGateway(`${name}-igw`, {
            vpcId: vpc.id,
            tags: { Name: `${name}-igw`, ...args.tags },
        }, childOpts);

        this.internetGatewayId = igw.id;

        // Get availability zones dynamically
        const azs = aws.getAvailabilityZonesOutput({ state: "available" });

        // Public subnets
        this.publicSubnetIds = [];
        this.privateSubnetIds = [];

        for (let i = 0; i < numberOfAzs; i++) {
            const az = azs.names.apply(names => names[i]);

            const publicSubnet = new aws.ec2.Subnet(`${name}-public-${i}`, {
                vpcId: vpc.id,
                cidrBlock: `10.0.${i}.0/24`,
                availabilityZone: az,
                mapPublicIpOnLaunch: true,
                tags: { Name: `${name}-public-${i}`, Type: "public", ...args.tags },
            }, childOpts);

            this.publicSubnetIds.push(publicSubnet.id);

            const privateSubnet = new aws.ec2.Subnet(`${name}-private-${i}`, {
                vpcId: vpc.id,
                cidrBlock: `10.0.${i + 100}.0/24`,
                availabilityZone: az,
                tags: { Name: `${name}-private-${i}`, Type: "private", ...args.tags },
            }, childOpts);

            this.privateSubnetIds.push(privateSubnet.id);
        }

        // Route table for public subnets
        const publicRt = new aws.ec2.RouteTable(`${name}-public-rt`, {
            vpcId: vpc.id,
            routes: [{
                cidrBlock: "0.0.0.0/0",
                gatewayId: igw.id,
            }],
            tags: { Name: `${name}-public-rt`, ...args.tags },
        }, childOpts);

        // Associate public subnets with the route table
        for (let i = 0; i < numberOfAzs; i++) {
            new aws.ec2.RouteTableAssociation(`${name}-public-rta-${i}`, {
                subnetId: this.publicSubnetIds[i],
                routeTableId: publicRt.id,
            }, childOpts);
        }

        this.registerOutputs({
            vpcId: this.vpcId,
            publicSubnetIds: this.publicSubnetIds,
            privateSubnetIds: this.privateSubnetIds,
        });
    }
}
```

### Step 4 — Use the components

```typescript
// index.ts
import { S3Website } from "./components/s3-website";
import { Vpc } from "./components/vpc";

// Now infrastructure is as simple as:
const website = new S3Website("my-site", {
    tags: { Project: "lab-05" },
});

const network = new Vpc("main", {
    cidrBlock: "10.0.0.0/16",
    numberOfAzs: 2,
    enableNatGateway: false,
    tags: { Project: "lab-05" },
});

export const websiteUrl = website.websiteUrl;
export const vpcId = network.vpcId;
export const publicSubnets = network.publicSubnetIds.map(id => id);
```

### Lab 5 — Key Concepts Learned
- `ComponentResource` pattern
- `registerOutputs()` for component outputs
- `parent` option for resource hierarchy
- Building reusable infrastructure abstractions

---

## Lab 6: Data Sources, Dynamic Lookups & Providers

**Objective:** Use Pulumi data sources to query existing AWS resources, configure multiple providers, and manage multi-region/multi-account deployments.

**Time estimate:** 60 minutes

### Step 1 — Data sources (get* functions)

```typescript
import * as pulumi from "@pulumi/pulumi";
import * as aws from "@pulumi/aws";

// Get current AWS identity
const caller = aws.getCallerIdentityOutput();
const region = aws.getRegionOutput();
const partition = aws.getPartitionOutput();

// Get the latest Amazon Linux 2023 AMI dynamically
const ami = aws.ec2.getAmiOutput({
    mostRecent: true,
    owners: ["amazon"],
    filters: [
        { name: "name", values: ["al2023-ami-*-x86_64"] },
        { name: "virtualization-type", values: ["hvm"] },
        { name: "state", values: ["available"] },
    ],
});

// Get an existing VPC by tag
const existingVpc = aws.ec2.getVpcOutput({
    filters: [{ name: "tag:Name", values: ["main-vpc"] }],
});

// Get existing subnets
const existingSubnets = aws.ec2.getSubnetsOutput({
    filters: [
        { name: "vpc-id", values: [existingVpc.id] },
        { name: "tag:Type", values: ["public"] },
    ],
});

export const currentAccount = caller.accountId;
export const currentRegion = region.name;
export const latestAmiId = ami.id;
```

### Step 2 — Explicit providers

```typescript
// Create a provider for a different region
const usWest2Provider = new aws.Provider("us-west-2", {
    region: "us-west-2",
});

const euWest1Provider = new aws.Provider("eu-west-1", {
    region: "eu-west-1",
});

// Create resources in specific regions
const westBucket = new aws.s3.BucketV2("west-bucket", {
    tags: { Region: "us-west-2" },
}, { provider: usWest2Provider });

const euBucket = new aws.s3.BucketV2("eu-bucket", {
    tags: { Region: "eu-west-1" },
}, { provider: euWest1Provider });

// Cross-account deployment using assume role
const crossAccountProvider = new aws.Provider("cross-account", {
    region: "us-east-1",
    assumeRole: {
        roleArn: "arn:aws:iam::123456789012:role/PulumiDeployRole",
        sessionName: "PulumiDeploy",
    },
});
```

### Step 3 — Version pinning providers

```typescript
// pulumi/package.json — pin provider versions
// "@pulumi/aws": "^6.0.0"

// In code, use ProviderFunctions for specific API versions
// This is important for stability in production
```

---

# PHASE 2 — CORE AWS SERVICES
## Labs 7–13: Essential AWS Patterns

---

## Lab 7: EC2, Security Groups & Key Pairs

**Objective:** Deploy EC2 instances with proper networking, security groups, user data scripts, and SSH access.

**Time estimate:** 90 minutes

### Step 1 — Set up

```bash
mkdir lab-07-ec2 && cd lab-07-ec2
pulumi new aws-typescript --name lab-07-ec2
```

### Step 2 — Create complete EC2 infrastructure

```typescript
import * as pulumi from "@pulumi/pulumi";
import * as aws from "@pulumi/aws";
import * as tls from "@pulumi/tls";

const config = new pulumi.Config();
const instanceType = config.get("instanceType") || "t3.micro";

// Get latest Amazon Linux 2023 AMI
const ami = aws.ec2.getAmiOutput({
    mostRecent: true,
    owners: ["amazon"],
    filters: [
        { name: "name", values: ["al2023-ami-*-x86_64"] },
        { name: "virtualization-type", values: ["hvm"] },
    ],
});

// Create a VPC for this lab
const vpc = new aws.ec2.Vpc("lab-vpc", {
    cidrBlock: "10.0.0.0/16",
    enableDnsHostnames: true,
    tags: { Name: "lab-07-vpc" },
});

const igw = new aws.ec2.InternetGateway("lab-igw", {
    vpcId: vpc.id,
});

const subnet = new aws.ec2.Subnet("lab-subnet", {
    vpcId: vpc.id,
    cidrBlock: "10.0.1.0/24",
    availabilityZone: "us-east-1a",
    mapPublicIpOnLaunch: true,
});

const routeTable = new aws.ec2.RouteTable("lab-rt", {
    vpcId: vpc.id,
    routes: [{ cidrBlock: "0.0.0.0/0", gatewayId: igw.id }],
});

new aws.ec2.RouteTableAssociation("lab-rta", {
    subnetId: subnet.id,
    routeTableId: routeTable.id,
});

// Security group for web server
const webSg = new aws.ec2.SecurityGroup("web-sg", {
    vpcId: vpc.id,
    description: "Security group for web server",
    ingress: [
        {
            description: "HTTP from anywhere",
            fromPort: 80,
            toPort: 80,
            protocol: "tcp",
            cidrBlocks: ["0.0.0.0/0"],
        },
        {
            description: "SSH from anywhere (restrict in prod!)",
            fromPort: 22,
            toPort: 22,
            protocol: "tcp",
            cidrBlocks: ["0.0.0.0/0"],
        },
    ],
    egress: [{
        fromPort: 0,
        toPort: 0,
        protocol: "-1",
        cidrBlocks: ["0.0.0.0/0"],
    }],
    tags: { Name: "web-sg" },
});

// Generate an SSH key pair using the TLS provider
const sshKey = new tls.PrivateKey("ssh-key", {
    algorithm: "RSA",
    rsaBits: 4096,
});

const keyPair = new aws.ec2.KeyPair("lab-key-pair", {
    publicKey: sshKey.publicKeyOpenssh,
});

// Save private key to local file (for SSH access)
const privateKeyFile = new pulumi.asset.StringAsset(
    sshKey.privateKeyPem.apply(k => k)
);

// User data script — runs on first boot
const userDataScript = `#!/bin/bash
set -ex

# Update system
dnf update -y

# Install and start nginx
dnf install -y nginx
systemctl enable nginx
systemctl start nginx

# Create a test page
cat > /usr/share/nginx/html/index.html << 'HTML'
<!DOCTYPE html>
<html>
<head><title>Pulumi Lab 07</title></head>
<body>
  <h1>Hello from Pulumi!</h1>
  <p>Instance ID: $(curl -s http://169.254.169.254/latest/meta-data/instance-id)</p>
  <p>Region: $(curl -s http://169.254.169.254/latest/meta-data/placement/region)</p>
</body>
</html>
HTML

echo "User data complete"
`;

// The EC2 instance
const webInstance = new aws.ec2.Instance("web-server", {
    ami: ami.id,
    instanceType: instanceType,
    subnetId: subnet.id,
    vpcSecurityGroupIds: [webSg.id],
    keyName: keyPair.keyName,
    userData: userDataScript,
    // IMDSv2 required (security best practice)
    metadataOptions: {
        httpTokens: "required",
        httpEndpoint: "enabled",
    },
    rootBlockDevice: {
        volumeType: "gp3",
        volumeSize: 20,
        encrypted: true,
        deleteOnTermination: true,
    },
    tags: {
        Name: "lab-07-web-server",
        ManagedBy: "pulumi",
    },
});

// Elastic IP for stable public address
const eip = new aws.ec2.Eip("web-eip", {
    domain: "vpc",
    instance: webInstance.id,
    tags: { Name: "web-eip" },
});

export const instanceId = webInstance.id;
export const publicIp = eip.publicIp;
export const publicDns = webInstance.publicDns;
export const sshCommand = pulumi.interpolate`ssh -i key.pem ec2-user@${eip.publicIp}`;
export const httpUrl = pulumi.interpolate`http://${eip.publicIp}`;
```

### Step 3 — IAM Instance Profile

```typescript
// Add to index.ts — give the instance an IAM role
const instanceRole = new aws.iam.Role("instance-role", {
    assumeRolePolicy: JSON.stringify({
        Version: "2012-10-17",
        Statement: [{
            Effect: "Allow",
            Principal: { Service: "ec2.amazonaws.com" },
            Action: "sts:AssumeRole",
        }],
    }),
    tags: { Name: "instance-role" },
});

// Attach AWS managed policies
new aws.iam.RolePolicyAttachment("ssm-policy", {
    role: instanceRole.name,
    policyArn: "arn:aws:iam::aws:policy/AmazonSSMManagedInstanceCore",
});

// Attach a custom policy
const customPolicy = new aws.iam.Policy("s3-read-policy", {
    policy: JSON.stringify({
        Version: "2012-10-17",
        Statement: [{
            Effect: "Allow",
            Action: ["s3:GetObject", "s3:ListBucket"],
            Resource: "*",
        }],
    }),
});

new aws.iam.RolePolicyAttachment("s3-read-attachment", {
    role: instanceRole.name,
    policyArn: customPolicy.arn,
});

const instanceProfile = new aws.iam.InstanceProfile("instance-profile", {
    role: instanceRole.name,
});

// Add iamInstanceProfile to the EC2 instance:
// iamInstanceProfile: instanceProfile.name,
```

---

## Lab 8: VPC — Full Production-Grade Networking

**Objective:** Build a production-grade multi-AZ VPC with public/private subnets, NAT Gateways, NACLs, VPC Flow Logs, and VPC endpoints.

**Time estimate:** 2 hours

```typescript
import * as pulumi from "@pulumi/pulumi";
import * as aws from "@pulumi/aws";

const config = new pulumi.Config();
const vpcCidr = config.get("vpcCidr") || "10.0.0.0/16";
const azCount = config.getNumber("azCount") || 3;

// Get available AZs
const availableAzs = aws.getAvailabilityZonesOutput({ state: "available" });

// === VPC ===
const vpc = new aws.ec2.Vpc("prod-vpc", {
    cidrBlock: vpcCidr,
    enableDnsHostnames: true,
    enableDnsSupport: true,
    tags: { Name: "prod-vpc" },
});

// === Internet Gateway ===
const igw = new aws.ec2.InternetGateway("prod-igw", {
    vpcId: vpc.id,
    tags: { Name: "prod-igw" },
});

// === Subnets (3-tier: public, private, isolated/database) ===
const publicSubnets: aws.ec2.Subnet[] = [];
const privateSubnets: aws.ec2.Subnet[] = [];
const isolatedSubnets: aws.ec2.Subnet[] = [];
const eips: aws.ec2.Eip[] = [];
const natGateways: aws.ec2.NatGateway[] = [];

for (let i = 0; i < azCount; i++) {
    const az = availableAzs.names.apply(names => names[i]);

    // Public subnet
    const pub = new aws.ec2.Subnet(`public-${i}`, {
        vpcId: vpc.id,
        cidrBlock: `10.0.${i}.0/24`,
        availabilityZone: az,
        mapPublicIpOnLaunch: true,
        tags: { Name: `public-${i}`, Type: "public", "kubernetes.io/role/elb": "1" },
    });
    publicSubnets.push(pub);

    // Private subnet (for app servers)
    const priv = new aws.ec2.Subnet(`private-${i}`, {
        vpcId: vpc.id,
        cidrBlock: `10.0.${i + 10}.0/24`,
        availabilityZone: az,
        tags: { Name: `private-${i}`, Type: "private", "kubernetes.io/role/internal-elb": "1" },
    });
    privateSubnets.push(priv);

    // Isolated subnet (for databases — no internet access)
    const iso = new aws.ec2.Subnet(`isolated-${i}`, {
        vpcId: vpc.id,
        cidrBlock: `10.0.${i + 20}.0/24`,
        availabilityZone: az,
        tags: { Name: `isolated-${i}`, Type: "isolated" },
    });
    isolatedSubnets.push(iso);

    // NAT Gateway per AZ (high availability)
    const eip = new aws.ec2.Eip(`nat-eip-${i}`, {
        domain: "vpc",
        tags: { Name: `nat-eip-${i}` },
    });
    eips.push(eip);

    const nat = new aws.ec2.NatGateway(`nat-${i}`, {
        subnetId: pub.id,
        allocationId: eip.id,
        tags: { Name: `nat-${i}` },
    }, { dependsOn: [igw] });
    natGateways.push(nat);
}

// === Route Tables ===

// Public route table (routes to IGW)
const publicRt = new aws.ec2.RouteTable("public-rt", {
    vpcId: vpc.id,
    routes: [{ cidrBlock: "0.0.0.0/0", gatewayId: igw.id }],
    tags: { Name: "public-rt" },
});

for (let i = 0; i < azCount; i++) {
    new aws.ec2.RouteTableAssociation(`public-rta-${i}`, {
        subnetId: publicSubnets[i].id,
        routeTableId: publicRt.id,
    });

    // Each private subnet has its own route table (routes to its AZ's NAT)
    const privateRt = new aws.ec2.RouteTable(`private-rt-${i}`, {
        vpcId: vpc.id,
        routes: [{ cidrBlock: "0.0.0.0/0", natGatewayId: natGateways[i].id }],
        tags: { Name: `private-rt-${i}` },
    });

    new aws.ec2.RouteTableAssociation(`private-rta-${i}`, {
        subnetId: privateSubnets[i].id,
        routeTableId: privateRt.id,
    });
}

// === VPC Flow Logs (security best practice) ===
const flowLogGroup = new aws.cloudwatch.LogGroup("vpc-flow-logs", {
    retentionInDays: 30,
    tags: { Name: "vpc-flow-logs" },
});

const flowLogRole = new aws.iam.Role("flow-log-role", {
    assumeRolePolicy: JSON.stringify({
        Version: "2012-10-17",
        Statement: [{
            Effect: "Allow",
            Principal: { Service: "vpc-flow-logs.amazonaws.com" },
            Action: "sts:AssumeRole",
        }],
    }),
});

new aws.iam.RolePolicy("flow-log-policy", {
    role: flowLogRole.id,
    policy: JSON.stringify({
        Version: "2012-10-17",
        Statement: [{
            Effect: "Allow",
            Action: [
                "logs:CreateLogGroup",
                "logs:CreateLogStream",
                "logs:PutLogEvents",
                "logs:DescribeLogGroups",
                "logs:DescribeLogStreams",
            ],
            Resource: "*",
        }],
    }),
});

new aws.ec2.FlowLog("vpc-flow-log", {
    vpcId: vpc.id,
    trafficType: "ALL",
    iamRoleArn: flowLogRole.arn,
    logDestination: flowLogGroup.arn,
});

// === VPC Endpoints (private connectivity to AWS services) ===

// S3 Gateway endpoint (free, no data transfer charges)
const s3Endpoint = new aws.ec2.VpcEndpoint("s3-endpoint", {
    vpcId: vpc.id,
    serviceName: pulumi.interpolate`com.amazonaws.${aws.getRegionOutput().name}.s3`,
    vpcEndpointType: "Gateway",
    routeTableIds: [publicRt.id],
});

export const vpcId = vpc.id;
export const publicSubnetIds = publicSubnets.map(s => s.id);
export const privateSubnetIds = privateSubnets.map(s => s.id);
export const isolatedSubnetIds = isolatedSubnets.map(s => s.id);
```

---

## Lab 9: RDS — Managed Databases

**Objective:** Deploy Aurora PostgreSQL with multi-AZ, parameter groups, subnet groups, and automated backups.

**Time estimate:** 90 minutes

```typescript
import * as pulumi from "@pulumi/pulumi";
import * as aws from "@pulumi/aws";
import * as random from "@pulumi/random";

const config = new pulumi.Config();
const dbPassword = config.requireSecret("dbPassword");

// Assume we have the VPC from Lab 8 (use cross-stack references in real scenarios)
// For this lab, create a simple VPC
const vpc = new aws.ec2.Vpc("db-vpc", { cidrBlock: "10.0.0.0/16" });

const subnet1 = new aws.ec2.Subnet("db-subnet-1", {
    vpcId: vpc.id, cidrBlock: "10.0.1.0/24", availabilityZone: "us-east-1a",
});
const subnet2 = new aws.ec2.Subnet("db-subnet-2", {
    vpcId: vpc.id, cidrBlock: "10.0.2.0/24", availabilityZone: "us-east-1b",
});
const subnet3 = new aws.ec2.Subnet("db-subnet-3", {
    vpcId: vpc.id, cidrBlock: "10.0.3.0/24", availabilityZone: "us-east-1c",
});

// Database security group (restrict access!)
const dbSg = new aws.ec2.SecurityGroup("db-sg", {
    vpcId: vpc.id,
    description: "RDS security group",
    ingress: [{
        fromPort: 5432,
        toPort: 5432,
        protocol: "tcp",
        cidrBlocks: ["10.0.0.0/8"],  // Only internal traffic
    }],
    egress: [{ fromPort: 0, toPort: 0, protocol: "-1", cidrBlocks: ["0.0.0.0/0"] }],
});

// Subnet group — spans multiple AZs
const dbSubnetGroup = new aws.rds.SubnetGroup("db-subnet-group", {
    subnetIds: [subnet1.id, subnet2.id, subnet3.id],
    tags: { Name: "db-subnet-group" },
});

// Parameter group for PostgreSQL tuning
const dbParamGroup = new aws.rds.ClusterParameterGroup("aurora-pg-params", {
    family: "aurora-postgresql15",
    description: "Custom Aurora PostgreSQL parameters",
    parameters: [
        { name: "log_statement", value: "all" },
        { name: "log_min_duration_statement", value: "1000" },  // Log queries > 1s
        { name: "shared_preload_libraries", value: "pg_stat_statements" },
    ],
});

// Generate a random DB identifier suffix
const dbSuffix = new random.RandomString("db-suffix", {
    length: 6,
    special: false,
    upper: false,
});

// Aurora PostgreSQL cluster (multi-writer available with Aurora v3+)
const cluster = new aws.rds.Cluster("aurora-cluster", {
    clusterIdentifier: pulumi.interpolate`aurora-cluster-${dbSuffix.result}`,
    engine: aws.rds.EngineType.AuroraPostgresql,
    engineVersion: "15.4",
    engineMode: "provisioned",
    databaseName: "appdb",
    masterUsername: "dbadmin",
    masterPassword: dbPassword,
    dbSubnetGroupName: dbSubnetGroup.name,
    vpcSecurityGroupIds: [dbSg.id],
    dbClusterParameterGroupName: dbParamGroup.name,

    // Backup configuration
    backupRetentionPeriod: 7,
    preferredBackupWindow: "03:00-04:00",
    preferredMaintenanceWindow: "sun:04:00-sun:05:00",

    // Storage
    storageEncrypted: true,

    // Protection
    deletionProtection: false,  // Set to true in production
    skipFinalSnapshot: true,    // Set to false in production
    finalSnapshotIdentifier: "aurora-cluster-final-snapshot",

    // Enable enhanced monitoring
    enabledCloudwatchLogsExports: ["postgresql"],

    tags: { ManagedBy: "pulumi" },
});

// Writer instance
const writerInstance = new aws.rds.ClusterInstance("aurora-writer", {
    clusterIdentifier: cluster.id,
    instanceClass: "db.r6g.large",
    engine: aws.rds.EngineType.AuroraPostgresql,
    engineVersion: cluster.engineVersion,
    dbSubnetGroupName: dbSubnetGroup.name,

    // Enhanced monitoring
    monitoringInterval: 60,
    monitoringRoleArn: createMonitoringRole().arn,

    performanceInsightsEnabled: true,
    performanceInsightsRetentionPeriod: 7,

    autoMinorVersionUpgrade: true,
    tags: { Name: "aurora-writer", Role: "writer" },
});

// Reader instance (for read scaling)
const readerInstance = new aws.rds.ClusterInstance("aurora-reader", {
    clusterIdentifier: cluster.id,
    instanceClass: "db.r6g.large",
    engine: aws.rds.EngineType.AuroraPostgresql,
    engineVersion: cluster.engineVersion,
    dbSubnetGroupName: dbSubnetGroup.name,
    promotionTier: 1,
    tags: { Name: "aurora-reader", Role: "reader" },
});

function createMonitoringRole(): aws.iam.Role {
    const role = new aws.iam.Role("rds-monitoring-role", {
        assumeRolePolicy: JSON.stringify({
            Version: "2012-10-17",
            Statement: [{
                Effect: "Allow",
                Principal: { Service: "monitoring.rds.amazonaws.com" },
                Action: "sts:AssumeRole",
            }],
        }),
    });
    new aws.iam.RolePolicyAttachment("rds-monitoring-policy", {
        role: role.name,
        policyArn: "arn:aws:iam::aws:policy/service-role/AmazonRDSEnhancedMonitoringRole",
    });
    return role;
}

export const clusterEndpoint = cluster.endpoint;
export const clusterReaderEndpoint = cluster.readerEndpoint;
export const clusterPort = cluster.port;
export const databaseName = cluster.databaseName;
```

---

## Lab 10: Lambda Functions & Function URLs

**Objective:** Deploy Lambda functions with proper IAM roles, layers, environment variables, and function URLs.

**Time estimate:** 90 minutes

```typescript
import * as pulumi from "@pulumi/pulumi";
import * as aws from "@pulumi/aws";

// Lambda execution role
const lambdaRole = new aws.iam.Role("lambda-role", {
    assumeRolePolicy: JSON.stringify({
        Version: "2012-10-17",
        Statement: [{
            Effect: "Allow",
            Principal: { Service: "lambda.amazonaws.com" },
            Action: "sts:AssumeRole",
        }],
    }),
});

// Attach basic execution policy (CloudWatch logs)
new aws.iam.RolePolicyAttachment("lambda-basic-policy", {
    role: lambdaRole.name,
    policyArn: "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole",
});

// Custom policy for Lambda-specific access
new aws.iam.RolePolicy("lambda-custom-policy", {
    role: lambdaRole.id,
    policy: JSON.stringify({
        Version: "2012-10-17",
        Statement: [{
            Effect: "Allow",
            Action: ["s3:GetObject", "s3:PutObject"],
            Resource: "arn:aws:s3:::my-app-bucket/*",
        }],
    }),
});

// CloudWatch log group with retention
const logGroup = new aws.cloudwatch.LogGroup("api-function-logs", {
    name: "/aws/lambda/api-function",
    retentionInDays: 14,
});

// Lambda function using inline code (for simple cases)
const helloFunction = new aws.lambda.Function("hello-function", {
    name: "hello-function",
    runtime: aws.lambda.Runtime.NodeJS20dX,
    role: lambdaRole.arn,
    handler: "index.handler",
    // Inline code using pulumi.asset
    code: new pulumi.asset.AssetArchive({
        "index.js": new pulumi.asset.StringAsset(`
exports.handler = async (event) => {
    console.log("Event:", JSON.stringify(event, null, 2));
    return {
        statusCode: 200,
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
            message: "Hello from Pulumi Lambda!",
            timestamp: new Date().toISOString(),
        }),
    };
};
        `),
    }),
    timeout: 30,
    memorySize: 256,
    environment: {
        variables: {
            STAGE: "dev",
            LOG_LEVEL: "INFO",
        },
    },
    // Dead letter queue for failed invocations
    deadLetterConfig: {
        targetArn: createDLQ().arn,
    },
    tracingConfig: {
        mode: "Active",  // X-Ray tracing
    },
    tags: { ManagedBy: "pulumi" },
}, { dependsOn: [logGroup] });

function createDLQ(): aws.sqs.Queue {
    return new aws.sqs.Queue("lambda-dlq", {
        name: "lambda-dlq",
        messageRetentionSeconds: 1209600,  // 14 days
        tags: { Purpose: "lambda-dlq" },
    });
}

// Function URL (HTTP endpoint without API Gateway)
const functionUrl = new aws.lambda.FunctionUrl("hello-function-url", {
    functionName: helloFunction.name,
    authorizationType: "NONE",  // Public endpoint
    cors: {
        allowCredentials: false,
        allowOrigins: ["*"],
        allowMethods: ["GET", "POST"],
        allowHeaders: ["content-type"],
    },
});

// Lambda from a ZIP file (for real applications)
const apiFunction = new aws.lambda.Function("api-function", {
    name: "api-function",
    runtime: aws.lambda.Runtime.NodeJS20dX,
    role: lambdaRole.arn,
    handler: "dist/index.handler",
    // Reference a local ZIP file
    code: new pulumi.asset.FileArchive("./lambda-src"),
    timeout: 60,
    memorySize: 512,
    environment: {
        variables: {
            DB_HOST: "my-db.cluster.us-east-1.rds.amazonaws.com",
            STAGE: pulumi.getStack(),
        },
    },
});

// Lambda alias and versioning (for blue/green deployments)
const lambdaVersion = new aws.lambda.FunctionEventInvokeConfig("api-invoke-config", {
    functionName: apiFunction.name,
    maximumRetryAttempts: 2,
    maximumEventAgeInSeconds: 3600,
});

export const functionArn = helloFunction.arn;
export const functionUrl_ = functionUrl.functionUrl;
```

---

## Lab 11: API Gateway + Lambda (REST API)

**Objective:** Build a full REST API with API Gateway v2 (HTTP API), Lambda integration, custom domain, and stages.

**Time estimate:** 2 hours

```typescript
import * as pulumi from "@pulumi/pulumi";
import * as aws from "@pulumi/aws";

// Reuse the Lambda role from Lab 10
const lambdaRole = new aws.iam.Role("api-lambda-role", {
    assumeRolePolicy: JSON.stringify({
        Version: "2012-10-17",
        Statement: [{
            Effect: "Allow",
            Principal: { Service: "lambda.amazonaws.com" },
            Action: "sts:AssumeRole",
        }],
    }),
});

new aws.iam.RolePolicyAttachment("api-lambda-basic", {
    role: lambdaRole.name,
    policyArn: "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole",
});

// Handler functions
const usersHandler = new aws.lambda.Function("users-handler", {
    runtime: aws.lambda.Runtime.NodeJS20dX,
    role: lambdaRole.arn,
    handler: "index.handler",
    code: new pulumi.asset.AssetArchive({
        "index.js": new pulumi.asset.StringAsset(`
exports.handler = async (event) => {
    const method = event.requestContext.http.method;
    const path = event.rawPath;
    const pathParams = event.pathParameters || {};

    if (method === 'GET' && path === '/users') {
        return { statusCode: 200, body: JSON.stringify([{ id: 1, name: 'Alice' }]) };
    }
    if (method === 'GET' && pathParams.userId) {
        return { statusCode: 200, body: JSON.stringify({ id: pathParams.userId, name: 'Alice' }) };
    }
    if (method === 'POST') {
        const body = JSON.parse(event.body || '{}');
        return { statusCode: 201, body: JSON.stringify({ id: 2, ...body }) };
    }
    return { statusCode: 404, body: JSON.stringify({ error: 'Not found' }) };
};
        `),
    }),
});

// HTTP API (API Gateway v2 — cheaper, lower latency than REST API)
const api = new aws.apigatewayv2.Api("users-api", {
    name: "users-api",
    protocolType: "HTTP",
    corsConfiguration: {
        allowOrigins: ["*"],
        allowMethods: ["GET", "POST", "PUT", "DELETE", "OPTIONS"],
        allowHeaders: ["content-type", "authorization"],
        maxAge: 86400,
    },
    tags: { ManagedBy: "pulumi" },
});

// Lambda integration
const lambdaIntegration = new aws.apigatewayv2.Integration("users-integration", {
    apiId: api.id,
    integrationType: "AWS_PROXY",
    integrationUri: usersHandler.arn,
    payloadFormatVersion: "2.0",
    timeoutMilliseconds: 29000,
});

// Routes
const getUsers = new aws.apigatewayv2.Route("get-users", {
    apiId: api.id,
    routeKey: "GET /users",
    target: pulumi.interpolate`integrations/${lambdaIntegration.id}`,
});

const getUserById = new aws.apigatewayv2.Route("get-user", {
    apiId: api.id,
    routeKey: "GET /users/{userId}",
    target: pulumi.interpolate`integrations/${lambdaIntegration.id}`,
});

const createUser = new aws.apigatewayv2.Route("create-user", {
    apiId: api.id,
    routeKey: "POST /users",
    target: pulumi.interpolate`integrations/${lambdaIntegration.id}`,
});

// Stage with access logging
const logGroup = new aws.cloudwatch.LogGroup("api-access-logs", {
    retentionInDays: 7,
});

const stage = new aws.apigatewayv2.Stage("api-stage", {
    apiId: api.id,
    name: "$default",
    autoDeploy: true,
    accessLogSettings: {
        destinationArn: logGroup.arn,
    },
    defaultRouteSettings: {
        throttlingBurstLimit: 100,
        throttlingRateLimit: 50,
        detailedMetricsEnabled: true,
    },
});

// Permission for API Gateway to invoke Lambda
new aws.lambda.Permission("api-lambda-permission", {
    action: "lambda:InvokeFunction",
    function: usersHandler.name,
    principal: "apigateway.amazonaws.com",
    sourceArn: pulumi.interpolate`${api.executionArn}/*/*`,
});

export const apiUrl = stage.invokeUrl;
export const apiId = api.id;
```

---

## Lab 12: ECS Fargate — Containerized Workloads

**Objective:** Deploy containerized applications on ECS Fargate with Application Load Balancer, service discovery, and auto-scaling.

**Time estimate:** 2 hours

```typescript
import * as pulumi from "@pulumi/pulumi";
import * as aws from "@pulumi/aws";

// VPC setup (abbreviated — use Lab 8's VPC component in real scenarios)
const vpc = new aws.ec2.Vpc("ecs-vpc", { cidrBlock: "10.0.0.0/16", enableDnsHostnames: true });
const igw = new aws.ec2.InternetGateway("ecs-igw", { vpcId: vpc.id });

const pubSubnet1 = new aws.ec2.Subnet("pub-subnet-1", { vpcId: vpc.id, cidrBlock: "10.0.1.0/24", availabilityZone: "us-east-1a", mapPublicIpOnLaunch: true });
const pubSubnet2 = new aws.ec2.Subnet("pub-subnet-2", { vpcId: vpc.id, cidrBlock: "10.0.2.0/24", availabilityZone: "us-east-1b", mapPublicIpOnLaunch: true });
const privSubnet1 = new aws.ec2.Subnet("priv-subnet-1", { vpcId: vpc.id, cidrBlock: "10.0.3.0/24", availabilityZone: "us-east-1a" });
const privSubnet2 = new aws.ec2.Subnet("priv-subnet-2", { vpcId: vpc.id, cidrBlock: "10.0.4.0/24", availabilityZone: "us-east-1b" });

const rt = new aws.ec2.RouteTable("pub-rt", { vpcId: vpc.id, routes: [{ cidrBlock: "0.0.0.0/0", gatewayId: igw.id }] });
new aws.ec2.RouteTableAssociation("pub-rta-1", { subnetId: pubSubnet1.id, routeTableId: rt.id });
new aws.ec2.RouteTableAssociation("pub-rta-2", { subnetId: pubSubnet2.id, routeTableId: rt.id });

// ECR Repository
const ecrRepo = new aws.ecr.Repository("app-repo", {
    name: "my-app",
    imageTagMutability: "MUTABLE",
    imageScanningConfiguration: { scanOnPush: true },
    encryptionConfigurations: [{ encryptionType: "AES256" }],
    tags: { ManagedBy: "pulumi" },
});

// ECR Lifecycle policy
new aws.ecr.LifecyclePolicy("app-repo-lifecycle", {
    repository: ecrRepo.name,
    policy: JSON.stringify({
        rules: [{
            rulePriority: 1,
            description: "Keep last 10 images",
            selection: { tagStatus: "any", countType: "imageCountMoreThan", countNumber: 10 },
            action: { type: "expire" },
        }],
    }),
});

// ECS Cluster
const cluster = new aws.ecs.Cluster("app-cluster", {
    name: "app-cluster",
    settings: [{ name: "containerInsights", value: "enabled" }],
    tags: { ManagedBy: "pulumi" },
});

// Capacity providers
new aws.ecs.ClusterCapacityProviders("app-cluster-capacity", {
    clusterName: cluster.name,
    capacityProviders: ["FARGATE", "FARGATE_SPOT"],
    defaultCapacityProviderStrategies: [
        { capacityProvider: "FARGATE", weight: 1, base: 1 },
        { capacityProvider: "FARGATE_SPOT", weight: 4 },
    ],
});

// Task execution role (used by ECS to pull image, write logs)
const taskExecutionRole = new aws.iam.Role("task-execution-role", {
    assumeRolePolicy: JSON.stringify({
        Version: "2012-10-17",
        Statement: [{
            Effect: "Allow",
            Principal: { Service: "ecs-tasks.amazonaws.com" },
            Action: "sts:AssumeRole",
        }],
    }),
});

new aws.iam.RolePolicyAttachment("task-execution-policy", {
    role: taskExecutionRole.name,
    policyArn: "arn:aws:iam::aws:policy/service-role/AmazonECSTaskExecutionRolePolicy",
});

// Task role (used by the container's application code)
const taskRole = new aws.iam.Role("task-role", {
    assumeRolePolicy: JSON.stringify({
        Version: "2012-10-17",
        Statement: [{
            Effect: "Allow",
            Principal: { Service: "ecs-tasks.amazonaws.com" },
            Action: "sts:AssumeRole",
        }],
    }),
});

// CloudWatch log group
const logGroup = new aws.cloudwatch.LogGroup("app-logs", {
    name: "/ecs/app",
    retentionInDays: 7,
});

// Task definition
const taskDefinition = new aws.ecs.TaskDefinition("app-task", {
    family: "app-task",
    cpu: "256",
    memory: "512",
    networkMode: "awsvpc",
    requiresCompatibilities: ["FARGATE"],
    executionRoleArn: taskExecutionRole.arn,
    taskRoleArn: taskRole.arn,
    containerDefinitions: pulumi.all([ecrRepo.repositoryUrl, logGroup.name])
        .apply(([repoUrl, logGroupName]) => JSON.stringify([{
            name: "app",
            image: `${repoUrl}:latest`,
            portMappings: [{ containerPort: 8080, protocol: "tcp" }],
            essential: true,
            environment: [
                { name: "PORT", value: "8080" },
                { name: "STAGE", value: pulumi.getStack() },
            ],
            logConfiguration: {
                logDriver: "awslogs",
                options: {
                    "awslogs-group": logGroupName,
                    "awslogs-region": "us-east-1",
                    "awslogs-stream-prefix": "app",
                },
            },
            healthCheck: {
                command: ["CMD-SHELL", "curl -f http://localhost:8080/health || exit 1"],
                interval: 30,
                timeout: 5,
                retries: 3,
                startPeriod: 60,
            },
        }])),
});

// Security groups
const albSg = new aws.ec2.SecurityGroup("alb-sg", {
    vpcId: vpc.id,
    ingress: [
        { fromPort: 80, toPort: 80, protocol: "tcp", cidrBlocks: ["0.0.0.0/0"] },
        { fromPort: 443, toPort: 443, protocol: "tcp", cidrBlocks: ["0.0.0.0/0"] },
    ],
    egress: [{ fromPort: 0, toPort: 0, protocol: "-1", cidrBlocks: ["0.0.0.0/0"] }],
});

const serviceSg = new aws.ec2.SecurityGroup("service-sg", {
    vpcId: vpc.id,
    ingress: [{
        fromPort: 8080, toPort: 8080, protocol: "tcp",
        securityGroups: [albSg.id],  // Only from ALB
    }],
    egress: [{ fromPort: 0, toPort: 0, protocol: "-1", cidrBlocks: ["0.0.0.0/0"] }],
});

// Application Load Balancer
const alb = new aws.lb.LoadBalancer("app-alb", {
    name: "app-alb",
    internal: false,
    loadBalancerType: "application",
    securityGroups: [albSg.id],
    subnets: [pubSubnet1.id, pubSubnet2.id],
    enableDeletionProtection: false,
    tags: { ManagedBy: "pulumi" },
});

const targetGroup = new aws.lb.TargetGroup("app-tg", {
    name: "app-tg",
    port: 8080,
    protocol: "HTTP",
    targetType: "ip",
    vpcId: vpc.id,
    healthCheck: {
        enabled: true,
        path: "/health",
        healthyThreshold: 2,
        unhealthyThreshold: 3,
        timeout: 5,
        interval: 30,
    },
});

const listener = new aws.lb.Listener("app-listener", {
    loadBalancerArn: alb.arn,
    port: 80,
    protocol: "HTTP",
    defaultActions: [{
        type: "forward",
        targetGroupArn: targetGroup.arn,
    }],
});

// ECS Service
const service = new aws.ecs.Service("app-service", {
    name: "app-service",
    cluster: cluster.id,
    taskDefinition: taskDefinition.arn,
    desiredCount: 2,
    launchType: "FARGATE",
    networkConfiguration: {
        subnets: [privSubnet1.id, privSubnet2.id],
        securityGroups: [serviceSg.id],
        assignPublicIp: false,
    },
    loadBalancers: [{
        targetGroupArn: targetGroup.arn,
        containerName: "app",
        containerPort: 8080,
    }],
    deploymentConfiguration: {
        minimumHealthyPercent: 50,
        maximumPercent: 200,
    },
    enableExecuteCommand: true,  // Allows `aws ecs execute-command` for debugging
}, { dependsOn: [listener] });

// Auto Scaling
const scalingTarget = new aws.appautoscaling.Target("service-scaling-target", {
    serviceNamespace: "ecs",
    resourceId: pulumi.interpolate`service/${cluster.name}/${service.name}`,
    scalableDimension: "ecs:service:DesiredCount",
    minCapacity: 2,
    maxCapacity: 20,
});

// CPU-based scaling
new aws.appautoscaling.Policy("cpu-scaling", {
    name: "cpu-scaling",
    serviceNamespace: scalingTarget.serviceNamespace,
    resourceId: scalingTarget.resourceId,
    scalableDimension: scalingTarget.scalableDimension,
    policyType: "TargetTrackingScaling",
    targetTrackingScalingPolicyConfiguration: {
        targetValue: 70,
        predefinedMetricSpecification: { predefinedMetricType: "ECSServiceAverageCPUUtilization" },
        scaleInCooldown: 300,
        scaleOutCooldown: 60,
    },
});

export const albDns = alb.dnsName;
export const serviceUrl = pulumi.interpolate`http://${alb.dnsName}`;
export const ecrRepoUrl = ecrRepo.repositoryUrl;
```

---

# PHASE 3 — INTERMEDIATE
## Labs 13–17: Advanced Patterns

---

## Lab 13: Cross-Stack References & Stack References

**Objective:** Split infrastructure into multiple stacks and share outputs between them using `StackReference`.

**Time estimate:** 60 minutes

### The Pattern: Layered Stacks

```
networking-stack  →  database-stack  →  application-stack
     ↓                    ↓                     ↓
   VPC IDs           RDS endpoints           ECS services
```

### Step 1 — Networking Stack (`stacks/networking/index.ts`)

```typescript
// This stack owns all networking resources
import * as aws from "@pulumi/aws";

const vpc = new aws.ec2.Vpc("main-vpc", { cidrBlock: "10.0.0.0/16" });
// ... (full VPC setup)

export const vpcId = vpc.id;
export const publicSubnetIds = ["subnet-1", "subnet-2"];
export const privateSubnetIds = ["subnet-3", "subnet-4"];
export const vpcCidr = vpc.cidrBlock;
```

### Step 2 — Application Stack reads from Networking Stack

```typescript
// stacks/application/index.ts
import * as pulumi from "@pulumi/pulumi";
import * as aws from "@pulumi/aws";

const config = new pulumi.Config();
const stack = pulumi.getStack();  // "dev", "staging", "prod"

// Reference the networking stack
const networkingStack = new pulumi.StackReference(
    `myorg/networking/${stack}`,  // Format: <org>/<project>/<stack>
);

// Read outputs from the networking stack
const vpcId = networkingStack.requireOutput("vpcId") as pulumi.Output<string>;
const privateSubnetIds = networkingStack.requireOutput("privateSubnetIds") as pulumi.Output<string[]>;

// Use the referenced values in resources
const appSg = new aws.ec2.SecurityGroup("app-sg", {
    vpcId: vpcId,  // From networking stack!
    description: "App security group",
    ingress: [{ fromPort: 8080, toPort: 8080, protocol: "tcp", cidrBlocks: ["10.0.0.0/8"] }],
    egress: [{ fromPort: 0, toPort: 0, protocol: "-1", cidrBlocks: ["0.0.0.0/0"] }],
});

export const securityGroupId = appSg.id;
```

### Step 3 — Monorepo structure with Pulumi

```
infrastructure/
├── Pulumi.yaml           ← workspace file
├── stacks/
│   ├── networking/
│   │   ├── Pulumi.yaml
│   │   ├── Pulumi.dev.yaml
│   │   ├── Pulumi.prod.yaml
│   │   └── index.ts
│   ├── database/
│   │   ├── Pulumi.yaml
│   │   └── index.ts
│   └── application/
│       ├── Pulumi.yaml
│       └── index.ts
└── components/           ← shared ComponentResources
    ├── vpc.ts
    ├── rds.ts
    └── ecs-service.ts
```

---

## Lab 14: Dynamic Providers — Custom Resources

**Objective:** Write a Pulumi Dynamic Provider to manage resources that don't have an official Pulumi provider.

**Time estimate:** 90 minutes

```typescript
import * as pulumi from "@pulumi/pulumi";

// Dynamic providers let you create custom resource types
// backed by any API or logic

// Example: A custom resource that manages a DNS record in a fictional DNS API

interface DnsRecordInputs {
    zone: string;
    name: string;
    type: string;
    value: string;
    ttl: number;
}

interface DnsRecordOutputs extends DnsRecordInputs {
    id: string;
}

const dnsProvider: pulumi.dynamic.ResourceProvider = {
    // Called when a new resource is created
    async create(inputs: DnsRecordInputs): Promise<pulumi.dynamic.CreateResult> {
        // In a real scenario, this would call an API
        console.log(`Creating DNS record ${inputs.name}.${inputs.zone}`);

        // Simulate API call
        const id = `dns-${Date.now()}-${Math.random().toString(36).slice(2)}`;

        return {
            id,
            outs: { ...inputs, id },
        };
    },

    // Called when a resource needs to be updated
    async update(id: string, olds: DnsRecordOutputs, news: DnsRecordInputs): Promise<pulumi.dynamic.UpdateResult> {
        console.log(`Updating DNS record ${id}`);

        // Call API to update
        return {
            outs: { ...news, id },
        };
    },

    // Called when a resource is deleted
    async delete(id: string, props: DnsRecordOutputs): Promise<void> {
        console.log(`Deleting DNS record ${id}`);
        // Call API to delete
    },

    // Called by `pulumi preview` to determine if an update is needed
    async diff(id: string, olds: DnsRecordOutputs, news: DnsRecordInputs): Promise<pulumi.dynamic.DiffResult> {
        const changes = (olds.value !== news.value) ||
                       (olds.ttl !== news.ttl) ||
                       (olds.type !== news.type);
        return { changes };
    },

    // Called by `pulumi refresh` to sync actual state
    async read(id: string, props: DnsRecordOutputs): Promise<pulumi.dynamic.ReadResult> {
        // Call API to get current state
        return { id, props };
    },
};

// The resource class that uses our provider
class DnsRecord extends pulumi.dynamic.Resource {
    public readonly zone!: pulumi.Output<string>;
    public readonly name!: pulumi.Output<string>;
    public readonly value!: pulumi.Output<string>;

    constructor(name: string, args: DnsRecordInputs, opts?: pulumi.CustomResourceOptions) {
        super(dnsProvider, name, { ...args }, opts);
    }
}

// Use the custom resource like any built-in resource
const record = new DnsRecord("my-record", {
    zone: "example.com",
    name: "api",
    type: "A",
    value: "1.2.3.4",
    ttl: 300,
});

export const recordId = record.id;
```

---

## Lab 15: Secrets Management — AWS Secrets Manager & Parameter Store

**Objective:** Store, retrieve, and rotate secrets securely using AWS Secrets Manager and SSM Parameter Store.

**Time estimate:** 60 minutes

```typescript
import * as pulumi from "@pulumi/pulumi";
import * as aws from "@pulumi/aws";

// === SSM Parameter Store ===

// Plaintext parameter
const appConfig = new aws.ssm.Parameter("app-config", {
    name: "/myapp/dev/config/api-url",
    type: "String",
    value: "https://api.example.com",
    description: "API URL for the application",
    tags: { ManagedBy: "pulumi" },
});

// SecureString parameter (encrypted with KMS)
const dbPassword = new aws.ssm.Parameter("db-password", {
    name: "/myapp/dev/secrets/db-password",
    type: "SecureString",
    value: (new pulumi.Config()).requireSecret("dbPassword"),
    description: "Database password",
    tags: { ManagedBy: "pulumi" },
});

// === AWS Secrets Manager ===

// Create a secret
const apiKey = new aws.secretsmanager.Secret("api-key", {
    name: "myapp/dev/api-key",
    description: "Third-party API key",
    recoveryWindowInDays: 7,  // 0 = immediate deletion
    tags: { ManagedBy: "pulumi" },
});

// Set the secret value
const apiKeyValue = new aws.secretsmanager.SecretVersion("api-key-value", {
    secretId: apiKey.id,
    secretString: (new pulumi.Config()).requireSecret("apiKey"),
});

// Structured secret (database credentials)
const dbSecret = new aws.secretsmanager.Secret("db-credentials", {
    name: "myapp/dev/db-credentials",
    description: "Database credentials",
});

const dbSecretValue = new aws.secretsmanager.SecretVersion("db-credentials-value", {
    secretId: dbSecret.id,
    secretString: pulumi.all([
        new pulumi.Config().requireSecret("dbPassword"),
        "mydb.cluster.us-east-1.rds.amazonaws.com",
    ]).apply(([password, host]) => JSON.stringify({
        username: "dbadmin",
        password,
        host,
        port: 5432,
        dbname: "appdb",
    })),
});

// Rotation (requires a rotation Lambda)
// new aws.secretsmanager.SecretRotation("db-rotation", {
//     secretId: dbSecret.id,
//     rotationLambdaArn: rotationLambda.arn,
//     rotationRules: { automaticallyAfterDays: 30 },
// });

// IAM policy to allow ECS tasks to read secrets
const secretsPolicy = new aws.iam.Policy("read-secrets-policy", {
    policy: pulumi.all([apiKey.arn, dbSecret.arn]).apply(([apiArn, dbArn]) =>
        JSON.stringify({
            Version: "2012-10-17",
            Statement: [
                {
                    Effect: "Allow",
                    Action: ["secretsmanager:GetSecretValue"],
                    Resource: [apiArn, dbArn],
                },
                {
                    Effect: "Allow",
                    Action: ["ssm:GetParameter", "ssm:GetParameters", "ssm:GetParametersByPath"],
                    Resource: "arn:aws:ssm:*:*:parameter/myapp/*",
                },
            ],
        })
    ),
});

export const ssmParamName = appConfig.name;
export const secretArn = apiKey.arn;
export const dbSecretArn = dbSecret.arn;
```

---

## Lab 16: CloudFront + S3 Static Website + ACM

**Objective:** Deploy a production-grade static website with CloudFront CDN, ACM certificate, and custom domain.

**Time estimate:** 90 minutes

```typescript
import * as pulumi from "@pulumi/pulumi";
import * as aws from "@pulumi/aws";

const config = new pulumi.Config();
const domainName = config.require("domainName");  // e.g., "myapp.example.com"
const zoneName = config.require("zoneName");       // e.g., "example.com"

// Get the Route53 hosted zone
const zone = aws.route53.getZoneOutput({ name: zoneName });

// ACM certificate MUST be in us-east-1 for CloudFront
const usEast1Provider = new aws.Provider("us-east-1", { region: "us-east-1" });

const certificate = new aws.acm.Certificate("site-cert", {
    domainName,
    validationMethod: "DNS",
    tags: { ManagedBy: "pulumi" },
}, { provider: usEast1Provider });

// DNS validation records
const certValidation = new aws.route53.Record("cert-validation", {
    zoneId: zone.zoneId,
    name: certificate.domainValidationOptions[0].resourceRecordName,
    type: certificate.domainValidationOptions[0].resourceRecordType,
    records: [certificate.domainValidationOptions[0].resourceRecordValue],
    ttl: 60,
});

const certValidationComplete = new aws.acm.CertificateValidation("cert-validation-complete", {
    certificateArn: certificate.arn,
    validationRecordFqdns: [certValidation.fqdn],
}, { provider: usEast1Provider });

// S3 bucket for website content
const siteBucket = new aws.s3.BucketV2("site-bucket", {
    tags: { ManagedBy: "pulumi" },
});

// Origin Access Control (OAC) — modern way to restrict S3 access to CloudFront only
const oac = new aws.cloudfront.OriginAccessControl("site-oac", {
    name: "site-oac",
    description: "Origin Access Control for static site",
    originAccessControlOriginType: "s3",
    signingBehavior: "always",
    signingProtocol: "sigv4",
});

// CloudFront distribution
const distribution = new aws.cloudfront.Distribution("site-distribution", {
    enabled: true,
    isIpv6Enabled: true,
    comment: `Static site: ${domainName}`,
    defaultRootObject: "index.html",
    aliases: [domainName],

    origins: [{
        domainName: siteBucket.bucketRegionalDomainName,
        originId: "S3Origin",
        originAccessControlId: oac.id,
    }],

    defaultCacheBehavior: {
        targetOriginId: "S3Origin",
        viewerProtocolPolicy: "redirect-to-https",
        allowedMethods: ["GET", "HEAD", "OPTIONS"],
        cachedMethods: ["GET", "HEAD"],
        forwardedValues: {
            queryString: false,
            cookies: { forward: "none" },
        },
        minTtl: 0,
        defaultTtl: 3600,
        maxTtl: 86400,
        compress: true,
        functionAssociations: [],
    },

    // Custom error pages (for SPA routing)
    customErrorResponses: [
        { errorCode: 403, responseCode: 200, responsePagePath: "/index.html", errorCachingMinTtl: 10 },
        { errorCode: 404, responseCode: 200, responsePagePath: "/index.html", errorCachingMinTtl: 10 },
    ],

    restrictions: {
        geoRestriction: { restrictionType: "none" },
    },

    viewerCertificate: {
        acmCertificateArn: certValidationComplete.certificateArn,
        sslSupportMethod: "sni-only",
        minimumProtocolVersion: "TLSv1.2_2021",
    },

    priceClass: "PriceClass_100",

    // Access logging
    loggingConfig: {
        bucket: new aws.s3.BucketV2("cf-logs-bucket", {}).bucketDomainName,
        prefix: "cf-logs/",
    },

    tags: { ManagedBy: "pulumi" },
}, { dependsOn: [certValidationComplete] });

// Bucket policy allowing CloudFront to read
new aws.s3.BucketPolicy("site-bucket-policy", {
    bucket: siteBucket.bucket,
    policy: pulumi.all([siteBucket.arn, distribution.arn]).apply(([bucketArn, distArn]) =>
        JSON.stringify({
            Version: "2012-10-17",
            Statement: [{
                Effect: "Allow",
                Principal: { Service: "cloudfront.amazonaws.com" },
                Action: "s3:GetObject",
                Resource: `${bucketArn}/*`,
                Condition: { StringEquals: { "AWS:SourceArn": distArn } },
            }],
        })
    ),
});

// Route53 alias record
new aws.route53.Record("site-record", {
    zoneId: zone.zoneId,
    name: domainName,
    type: "A",
    aliases: [{
        name: distribution.domainName,
        zoneId: distribution.hostedZoneId,
        evaluateTargetHealth: false,
    }],
});

export const cloudfrontUrl = distribution.domainName;
export const siteUrl = `https://${domainName}`;
export const bucketName = siteBucket.bucket;
export const distributionId = distribution.id;
```

---

# PHASE 4 — ADVANCED
## Labs 17–21: Expert-Level Patterns

---

## Lab 17: Policy as Code with CrossGuard

**Objective:** Write Pulumi CrossGuard policies to enforce organizational standards and prevent misconfigurations.

**Time estimate:** 90 minutes

```bash
# Install the policy SDK
npm install @pulumi/policy
```

```typescript
// policy/index.ts — A PolicyPack
import * as policy from "@pulumi/policy";

const awsPolicies = new policy.PolicyPack("aws-best-practices", {
    policies: [
        // === SECURITY POLICIES ===

        // No public S3 buckets
        {
            name: "no-public-s3",
            description: "S3 buckets must not allow public access",
            enforcementLevel: "mandatory",
            validateResource: (args, reportViolation) => {
                if (args.type === "aws:s3/bucketPublicAccessBlock:BucketPublicAccessBlock") {
                    const props = args.props as any;
                    if (!props.blockPublicAcls ||
                        !props.blockPublicPolicy ||
                        !props.ignorePublicAcls ||
                        !props.restrictPublicBuckets) {
                        reportViolation("S3 bucket must have all public access settings blocked.");
                    }
                }
            },
        },

        // Encrypted EBS volumes
        {
            name: "encrypted-ebs",
            description: "EBS volumes must be encrypted",
            enforcementLevel: "mandatory",
            validateResource: (args, reportViolation) => {
                if (args.type === "aws:ebs/volume:Volume") {
                    const props = args.props as any;
                    if (!props.encrypted) {
                        reportViolation("EBS volumes must be encrypted at rest.");
                    }
                }
            },
        },

        // EC2 IMDSv2 required
        {
            name: "imdsv2-required",
            description: "EC2 instances must use IMDSv2",
            enforcementLevel: "mandatory",
            validateResource: (args, reportViolation) => {
                if (args.type === "aws:ec2/instance:Instance") {
                    const props = args.props as any;
                    const metadataOptions = props.metadataOptions;
                    if (!metadataOptions || metadataOptions.httpTokens !== "required") {
                        reportViolation("EC2 instances must require IMDSv2 (httpTokens: required).");
                    }
                }
            },
        },

        // === COST POLICIES ===

        // Allowed EC2 instance types
        {
            name: "allowed-instance-types",
            description: "Only approved EC2 instance types allowed",
            enforcementLevel: "advisory",
            validateResource: (args, reportViolation) => {
                const allowedTypes = ["t3.micro", "t3.small", "t3.medium", "t3.large"];
                if (args.type === "aws:ec2/instance:Instance") {
                    const props = args.props as any;
                    if (!allowedTypes.includes(props.instanceType)) {
                        reportViolation(
                            `Instance type ${props.instanceType} is not in approved list: ${allowedTypes.join(", ")}`
                        );
                    }
                }
            },
        },

        // === GOVERNANCE POLICIES ===

        // Required tags
        {
            name: "required-tags",
            description: "All resources must have required tags",
            enforcementLevel: "mandatory",
            validateResource: (args, reportViolation) => {
                const requiredTags = ["Environment", "ManagedBy", "Team"];
                const tags = (args.props as any).tags || {};

                for (const tag of requiredTags) {
                    if (!tags[tag]) {
                        reportViolation(`Resource is missing required tag: ${tag}`);
                    }
                }
            },
        },

        // Stack-level: check overall resource count
        {
            name: "max-resources-per-stack",
            description: "Stacks should not have too many resources",
            enforcementLevel: "advisory",
            validateStack: (args, reportViolation) => {
                if (args.resources.length > 100) {
                    reportViolation(
                        `Stack has ${args.resources.length} resources. Consider splitting into multiple stacks.`
                    );
                }
            },
        },
    ],
});
```

```bash
# Apply the policy pack during preview/up
pulumi preview --policy-pack ./policy
pulumi up --policy-pack ./policy

# Or publish to Pulumi Cloud for org-wide enforcement
pulumi policy publish
pulumi policy enable myorg/aws-best-practices latest
```

---

## Lab 18: Pulumi Automation API

**Objective:** Embed Pulumi in a Node.js application to programmatically manage infrastructure (the foundation for building deployment platforms).

**Time estimate:** 2 hours

```typescript
// automation/deploy.ts
import { LocalWorkspace, LocalWorkspaceOptions, Stack } from "@pulumi/pulumi/automation";
import * as path from "path";

async function deployInfrastructure(
    projectName: string,
    stackName: string,
    environment: "dev" | "staging" | "prod"
) {
    console.log(`Deploying ${projectName} to ${environment}...`);

    // Define the Pulumi program inline (no separate file needed!)
    const program = async () => {
        const aws = await import("@pulumi/aws");
        const pulumi = await import("@pulumi/pulumi");

        const bucket = new aws.s3.BucketV2(`${environment}-bucket`, {
            tags: { Environment: environment, ManagedBy: "automation-api" },
        });

        return { bucketName: bucket.bucket, bucketArn: bucket.arn };
    };

    // Create or select a stack
    const stack = await LocalWorkspace.createOrSelectStack({
        stackName,
        projectName,
        program,
    });

    // Configure the stack
    await stack.setConfig("aws:region", { value: "us-east-1" });
    await stack.setConfig("environment", { value: environment });

    // Install plugins
    await stack.workspace.installPlugin("aws", "v6.0.0");

    // Run preview
    console.log("Running preview...");
    const previewResult = await stack.preview({ onOutput: console.log });
    console.log("Preview summary:", previewResult.changeSummary);

    // Deploy
    console.log("Deploying...");
    const upResult = await stack.up({ onOutput: console.log });

    if (upResult.summary.result !== "succeeded") {
        throw new Error(`Deployment failed: ${upResult.summary.message}`);
    }

    const outputs = upResult.outputs;
    return {
        bucketName: outputs.bucketName.value as string,
        bucketArn: outputs.bucketArn.value as string,
    };
}

async function destroyInfrastructure(projectName: string, stackName: string) {
    const stack = await LocalWorkspace.selectStack({
        stackName,
        projectName,
        program: async () => {},
    });

    const result = await stack.destroy({ onOutput: console.log });
    if (result.summary.result === "succeeded") {
        await stack.workspace.removeStack(stackName);
        console.log("Stack destroyed and removed.");
    }
}

// Express.js API example — infrastructure as a service
import express from "express";
const app = express();
app.use(express.json());

app.post("/deploy", async (req, res) => {
    const { environment, customer } = req.body;

    try {
        const result = await deployInfrastructure(
            "customer-infra",
            `${customer}-${environment}`,
            environment
        );
        res.json({ success: true, ...result });
    } catch (err: any) {
        res.status(500).json({ success: false, error: err.message });
    }
});

app.delete("/deploy/:customer/:environment", async (req, res) => {
    const { customer, environment } = req.params;
    try {
        await destroyInfrastructure("customer-infra", `${customer}-${environment}`);
        res.json({ success: true });
    } catch (err: any) {
        res.status(500).json({ success: false, error: err.message });
    }
});

app.listen(3000, () => console.log("Infrastructure API running on port 3000"));
```

---

## Lab 19: Testing Pulumi Programs

**Objective:** Write unit tests and integration tests for Pulumi infrastructure code using mocking.

**Time estimate:** 90 minutes

```typescript
// tests/infrastructure.test.ts
import * as pulumi from "@pulumi/pulumi";

// Mock Pulumi before importing any infrastructure code
pulumi.runtime.setMocks({
    newResource: (args: pulumi.runtime.MockResourceArgs): { id: string; state: any } => {
        // Return fake IDs and outputs for each resource type
        switch (args.type) {
            case "aws:s3/bucketV2:BucketV2":
                return {
                    id: `${args.name}-id`,
                    state: {
                        ...args.inputs,
                        bucket: `${args.name}-bucket-abc123`,
                        arn: `arn:aws:s3:::${args.name}-bucket-abc123`,
                        bucketRegionalDomainName: `${args.name}.s3.us-east-1.amazonaws.com`,
                    },
                };
            case "aws:ec2/vpc:Vpc":
                return {
                    id: `${args.name}-vpc-id`,
                    state: {
                        ...args.inputs,
                        id: `${args.name}-vpc-id`,
                        arn: `arn:aws:ec2:us-east-1:123456789:vpc/${args.name}-vpc-id`,
                    },
                };
            default:
                return { id: `${args.name}-id`, state: { ...args.inputs } };
        }
    },
    call: (args: pulumi.runtime.MockCallArgs) => {
        // Mock data sources
        switch (args.token) {
            case "aws:index/getRegion:getRegion":
                return { name: "us-east-1", id: "us-east-1" };
            case "aws:ec2/getAmi:getAmi":
                return { id: "ami-12345678", imageId: "ami-12345678" };
            default:
                return args.inputs;
        }
    },
}, "project", "dev");

// Now import the infrastructure (after mocks are set up)
import * as infra from "../index";

describe("S3 Bucket Tests", () => {
    it("should create a bucket with required tags", async () => {
        const tags = await infra.bucketTags;

        expect(tags).toBeDefined();
        expect(tags["Environment"]).toBeDefined();
        expect(tags["ManagedBy"]).toBe("pulumi");
    });

    it("should export a bucket name", async () => {
        const name = await infra.bucketName;
        expect(name).toBeTruthy();
        expect(typeof name).toBe("string");
    });
});

describe("Security Tests", () => {
    it("EC2 instances must use IMDSv2", async () => {
        // This test verifies your infrastructure code follows security best practices
        const resources = await getResources();

        for (const resource of resources.filter(r => r.type === "aws:ec2/instance:Instance")) {
            const metadataOptions = await resource.props.metadataOptions;
            expect(metadataOptions?.httpTokens).toBe("required");
        }
    });

    it("security groups should not allow all traffic on port 22 from 0.0.0.0/0 in prod", async () => {
        if (pulumi.getStack() !== "prod") return;

        const resources = await getResources();
        for (const resource of resources.filter(r => r.type === "aws:ec2/securityGroup:SecurityGroup")) {
            const ingress = await resource.props.ingress;
            const dangerousRule = ingress?.find((r: any) =>
                r.fromPort <= 22 && r.toPort >= 22 &&
                (r.cidrBlocks?.includes("0.0.0.0/0") || r.ipv6CidrBlocks?.includes("::/0"))
            );
            expect(dangerousRule).toBeUndefined();
        }
    });
});

// Helper to get all resources from the Pulumi engine (testing mode)
async function getResources() {
    return []; // In real tests, use pulumi.runtime.getResourceModule
}
```

```bash
# Run tests
npm test
# or with Jest
npx jest
```

---

## Lab 20: CI/CD Pipeline — GitHub Actions + Pulumi

**Objective:** Set up a complete CI/CD pipeline that previews on PRs and deploys on merge.

**Time estimate:** 90 minutes

```yaml
# .github/workflows/pulumi.yml
name: Pulumi Infrastructure

on:
  push:
    branches:
      - main
      - staging
  pull_request:
    branches:
      - main

env:
  PULUMI_ACCESS_TOKEN: ${{ secrets.PULUMI_ACCESS_TOKEN }}
  AWS_ACCESS_KEY_ID: ${{ secrets.AWS_ACCESS_KEY_ID }}
  AWS_SECRET_ACCESS_KEY: ${{ secrets.AWS_SECRET_ACCESS_KEY }}
  AWS_REGION: us-east-1

jobs:
  # Run on every PR — show what will change
  preview:
    name: Preview Changes
    runs-on: ubuntu-latest
    if: github.event_name == 'pull_request'

    steps:
      - uses: actions/checkout@v4

      - name: Setup Node.js
        uses: actions/setup-node@v4
        with:
          node-version: '20'
          cache: 'npm'

      - name: Install dependencies
        run: npm ci

      - name: Determine stack name
        id: stack
        run: |
          if [[ "${{ github.base_ref }}" == "main" ]]; then
            echo "stack=prod" >> $GITHUB_OUTPUT
          else
            echo "stack=dev" >> $GITHUB_OUTPUT
          fi

      - name: Run Pulumi Preview
        uses: pulumi/actions@v5
        with:
          command: preview
          stack-name: myorg/my-infra/${{ steps.stack.outputs.stack }}
          comment-on-pr: true
          github-token: ${{ secrets.GITHUB_TOKEN }}

  # Run tests
  test:
    name: Infrastructure Tests
    runs-on: ubuntu-latest

    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: '20'
          cache: 'npm'
      - run: npm ci
      - run: npm test

  # Deploy on merge to main
  deploy-prod:
    name: Deploy to Production
    runs-on: ubuntu-latest
    needs: [test]
    if: github.ref == 'refs/heads/main' && github.event_name == 'push'
    environment:
      name: production
      url: ${{ steps.deploy.outputs.site-url }}

    steps:
      - uses: actions/checkout@v4

      - name: Setup Node.js
        uses: actions/setup-node@v4
        with:
          node-version: '20'
          cache: 'npm'

      - name: Install dependencies
        run: npm ci

      - name: Deploy to Production
        id: deploy
        uses: pulumi/actions@v5
        with:
          command: up
          stack-name: myorg/my-infra/prod
          upsert: true

      - name: Notify Slack on success
        if: success()
        run: |
          curl -X POST ${{ secrets.SLACK_WEBHOOK }} \
            -H 'Content-type: application/json' \
            --data '{"text":"✅ Production deployment succeeded!"}'

      - name: Notify Slack on failure
        if: failure()
        run: |
          curl -X POST ${{ secrets.SLACK_WEBHOOK }} \
            -H 'Content-type: application/json' \
            --data '{"text":"🚨 Production deployment FAILED!"}'

  # Deploy to staging on push to staging branch
  deploy-staging:
    name: Deploy to Staging
    runs-on: ubuntu-latest
    needs: [test]
    if: github.ref == 'refs/heads/staging' && github.event_name == 'push'

    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with: { node-version: '20', cache: 'npm' }
      - run: npm ci
      - uses: pulumi/actions@v5
        with:
          command: up
          stack-name: myorg/my-infra/staging
```

---

# PHASE 5 — EXPERT
## Labs 21–25: Mastery Level

---

## Lab 21: EKS with Pulumi — Managed Kubernetes

**Objective:** Deploy a production-grade EKS cluster with managed node groups, IRSA (IAM Roles for Service Accounts), Cluster Autoscaler, and ALB Ingress Controller.

**Time estimate:** 3 hours

```typescript
import * as pulumi from "@pulumi/pulumi";
import * as aws from "@pulumi/aws";
import * as eks from "@pulumi/eks";

// EKS makes this dramatically simpler than raw CloudFormation/Terraform!
const cluster = new eks.Cluster("production", {
    version: "1.28",
    instanceType: "m5.large",
    desiredCapacity: 3,
    minSize: 3,
    maxSize: 10,
    enabledClusterLogTypes: ["api", "audit", "authenticator"],
    // OIDC provider for IRSA
    createOidcProvider: true,
    tags: { ManagedBy: "pulumi" },
});

// Managed node group (for system workloads)
const systemNodeGroup = new eks.ManagedNodeGroup("system-nodes", {
    cluster: cluster,
    nodeGroupName: "system",
    instanceTypes: ["m5.large"],
    scalingConfig: { desiredSize: 2, minSize: 2, maxSize: 5 },
    labels: { role: "system" },
    taints: [{ key: "dedicated", value: "system", effect: "NO_SCHEDULE" }],
    tags: { NodeGroup: "system" },
});

// App node group (for application workloads)
const appNodeGroup = new eks.ManagedNodeGroup("app-nodes", {
    cluster: cluster,
    nodeGroupName: "app",
    instanceTypes: ["m5.xlarge"],
    scalingConfig: { desiredSize: 3, minSize: 2, maxSize: 20 },
    labels: { role: "app" },
    tags: { NodeGroup: "app" },
});

// IRSA for AWS Load Balancer Controller
const albControllerRole = new aws.iam.Role("alb-controller-role", {
    assumeRolePolicy: cluster.core.oidcProvider!.url.apply(oidcUrl =>
        cluster.core.oidcProvider!.arn.apply(oidcArn => JSON.stringify({
            Version: "2012-10-17",
            Statement: [{
                Effect: "Allow",
                Principal: { Federated: oidcArn },
                Action: "sts:AssumeRoleWithWebIdentity",
                Condition: {
                    StringEquals: {
                        [`${oidcUrl}:sub`]: "system:serviceaccount:kube-system:aws-load-balancer-controller",
                        [`${oidcUrl}:aud`]: "sts.amazonaws.com",
                    },
                },
            }],
        }))
    ),
});

export const kubeconfig = cluster.kubeconfig;
export const clusterName = cluster.eksCluster.name;
```

---

## Lab 22: Multi-Region Active-Active with Route53

**Objective:** Deploy infrastructure across multiple AWS regions with latency-based routing and health checks.

**Time estimate:** 2 hours

```typescript
import * as pulumi from "@pulumi/pulumi";
import * as aws from "@pulumi/aws";

const regions = ["us-east-1", "eu-west-1", "ap-southeast-1"];

const providers = regions.map(region =>
    new aws.Provider(`provider-${region}`, { region })
);

// Deploy identical stacks in each region
const regionalResources = regions.map((region, idx) => {
    const provider = providers[idx];

    const bucket = new aws.s3.BucketV2(`app-bucket-${region}`, {
        tags: { Region: region },
    }, { provider });

    return { region, bucket };
});

// Route53 latency-based routing
const zone = aws.route53.getZoneOutput({ name: "example.com" });

regionalResources.forEach(({ region, bucket }, idx) => {
    const healthCheck = new aws.route53.HealthCheck(`hc-${region}`, {
        fqdn: bucket.bucketRegionalDomainName,
        type: "HTTP",
        resourcePath: "/health",
        failureThreshold: 3,
        requestInterval: 30,
    });

    new aws.route53.Record(`record-${region}`, {
        zoneId: zone.zoneId,
        name: "api.example.com",
        type: "A",
        setIdentifier: region,
        latencyRoutingPolicies: [{ region }],
        healthCheckId: healthCheck.id,
        aliases: [{
            name: bucket.bucketRegionalDomainName,
            zoneId: bucket.hostedZoneId,
            evaluateTargetHealth: true,
        }],
    });
});

export const regions_ = regions;
```

---

## Lab 23: Drift Detection & Remediation

**Objective:** Set up automated drift detection, alerting, and remediation using CloudWatch Events and the Automation API.

**Time estimate:** 2 hours

```typescript
// drift-detection/index.ts
import { LocalWorkspace } from "@pulumi/pulumi/automation";

async function detectAndRemediate(stackName: string, projectName: string) {
    const stack = await LocalWorkspace.selectStack({
        stackName,
        projectName,
        // Point to the stack's directory
        workDir: `/infrastructure/stacks/${projectName}`,
    });

    // Run refresh to detect drift
    console.log(`Checking for drift in ${stackName}...`);
    const refreshResult = await stack.refresh({ onOutput: console.log });

    // Check if there were any changes detected
    const driftDetected = Object.values(refreshResult.summary.resourceChanges || {})
        .some(count => (count as number) > 0);

    if (driftDetected) {
        console.log(`⚠️  Drift detected in ${stackName}!`);

        // Alert via SNS
        const sns = new (require("@aws-sdk/client-sns")).SNSClient({});
        await sns.send(new (require("@aws-sdk/client-sns")).PublishCommand({
            TopicArn: process.env.ALERT_SNS_TOPIC_ARN,
            Subject: `Pulumi Drift Detected: ${stackName}`,
            Message: JSON.stringify({ stack: stackName, changes: refreshResult.summary }),
        }));

        // Auto-remediate (optional — dangerous in production, use with caution)
        if (process.env.AUTO_REMEDIATE === "true") {
            console.log(`Remediating drift in ${stackName}...`);
            await stack.up({ onOutput: console.log });
            console.log("Remediation complete.");
        }
    } else {
        console.log(`✅ No drift detected in ${stackName}`);
    }

    return { driftDetected, stackName };
}

// Lambda handler for scheduled drift detection
export const handler = async () => {
    const stacks = JSON.parse(process.env.STACKS_TO_CHECK || "[]");

    const results = await Promise.all(
        stacks.map(({ stackName, projectName }: any) =>
            detectAndRemediate(stackName, projectName)
        )
    );

    return { statusCode: 200, body: JSON.stringify(results) };
};
```

---

## Lab 24: Advanced State Operations & Import at Scale

**Objective:** Import existing AWS infrastructure into Pulumi management at scale, including bulk import strategies.

**Time estimate:** 2 hours

```bash
# Step 1 — Import a single resource
pulumi import aws:s3/bucketV2:BucketV2 my-bucket my-existing-bucket-name

# Pulumi will:
# 1. Read the resource from AWS
# 2. Add it to the state file
# 3. Generate the TypeScript/Python code for you!
```

```typescript
// Step 2 — Bulk import using import configuration file

// Create an import.json file
const importConfig = {
    resources: [
        {
            type: "aws:ec2/vpc:Vpc",
            name: "main-vpc",
            id: "vpc-0123456789abcdef0",
        },
        {
            type: "aws:ec2/subnet:Subnet",
            name: "subnet-1",
            id: "subnet-0123456789abcdef0",
        },
        {
            type: "aws:s3/bucketV2:BucketV2",
            name: "data-bucket",
            id: "my-existing-data-bucket",
        },
    ],
};

// pulumi import --file import.json
```

```typescript
// Step 3 — Write import scripts using the Automation API
import { LocalWorkspace } from "@pulumi/pulumi/automation";
import { EC2Client, DescribeInstancesCommand } from "@aws-sdk/client-ec2";

async function importAllEC2Instances(stackName: string) {
    // Discover all EC2 instances
    const ec2 = new EC2Client({ region: "us-east-1" });
    const response = await ec2.send(new DescribeInstancesCommand({
        Filters: [{ Name: "tag:ManagedBy", Values: ["pulumi"] }],
    }));

    const instances = response.Reservations?.flatMap(r => r.Instances || []) || [];

    const stack = await LocalWorkspace.selectStack({ stackName, projectName: "my-infra", program: async () => {} });

    for (const instance of instances) {
        const instanceId = instance.InstanceId!;
        const name = instance.Tags?.find(t => t.Key === "Name")?.Value || instanceId;

        try {
            console.log(`Importing EC2 instance: ${name} (${instanceId})`);
            // Use automation API import
        } catch (err) {
            console.error(`Failed to import ${name}: ${err}`);
        }
    }
}
```

---

## Lab 25: Production Patterns — The Complete Architecture

**Objective:** Combine everything into a production-grade architecture with all best practices applied.

**Time estimate:** 4 hours (capstone project)

### Architecture Overview

```
├── infrastructure/
│   ├── components/              ← Reusable ComponentResources
│   │   ├── networking.ts        ← VPC, subnets, NAT, flow logs
│   │   ├── ecs-service.ts       ← ECS Fargate service
│   │   ├── rds-cluster.ts       ← Aurora cluster
│   │   └── cdn.ts               ← CloudFront + S3
│   ├── stacks/
│   │   ├── networking/          ← Network layer (VPC, subnets)
│   │   ├── data/                ← Data layer (RDS, ElastiCache, S3)
│   │   ├── platform/            ← Platform (ECS cluster, ECR, IAM)
│   │   └── application/         ← App services (ECS services, API GW)
│   ├── policy/                  ← CrossGuard policies
│   └── tests/                   ← Infrastructure tests
```

```typescript
// components/ecs-service.ts — The final, complete ECS service component

import * as pulumi from "@pulumi/pulumi";
import * as aws from "@pulumi/aws";

export interface EcsServiceArgs {
    clusterArn: pulumi.Input<string>;
    image: pulumi.Input<string>;
    cpu?: number;
    memory?: number;
    desiredCount?: number;
    minCount?: number;
    maxCount?: number;
    port: number;
    healthCheckPath: string;
    environment?: Record<string, pulumi.Input<string>>;
    secrets?: Record<string, pulumi.Input<string>>;  // SSM Parameter or Secrets Manager ARNs
    subnetIds: pulumi.Input<string>[];
    vpcId: pulumi.Input<string>;
    albListenerArn: pulumi.Input<string>;
    pathPattern?: string;
    tags?: Record<string, string>;
}

export class EcsService extends pulumi.ComponentResource {
    public readonly serviceArn: pulumi.Output<string>;
    public readonly targetGroupArn: pulumi.Output<string>;

    constructor(name: string, args: EcsServiceArgs, opts?: pulumi.ComponentResourceOptions) {
        super("myorg:components:EcsService", name, {}, opts);

        const childOpts = { parent: this };
        const cpu = args.cpu || 256;
        const memory = args.memory || 512;

        // Task execution role
        const executionRole = new aws.iam.Role(`${name}-exec-role`, {
            assumeRolePolicy: JSON.stringify({
                Version: "2012-10-17",
                Statement: [{
                    Effect: "Allow",
                    Principal: { Service: "ecs-tasks.amazonaws.com" },
                    Action: "sts:AssumeRole",
                }],
            }),
            tags: args.tags,
        }, childOpts);

        new aws.iam.RolePolicyAttachment(`${name}-exec-policy`, {
            role: executionRole.name,
            policyArn: "arn:aws:iam::aws:policy/service-role/AmazonECSTaskExecutionRolePolicy",
        }, childOpts);

        // Log group
        const logGroup = new aws.cloudwatch.LogGroup(`${name}-logs`, {
            name: `/ecs/${name}`,
            retentionInDays: 14,
            tags: args.tags,
        }, childOpts);

        // Task definition
        const taskDef = new aws.ecs.TaskDefinition(`${name}-task`, {
            family: name,
            cpu: cpu.toString(),
            memory: memory.toString(),
            networkMode: "awsvpc",
            requiresCompatibilities: ["FARGATE"],
            executionRoleArn: executionRole.arn,
            containerDefinitions: pulumi.all([
                args.image,
                logGroup.name,
                pulumi.output(args.environment || {}),
            ]).apply(([image, lgName, env]) => JSON.stringify([{
                name: "app",
                image,
                portMappings: [{ containerPort: args.port, protocol: "tcp" }],
                essential: true,
                environment: Object.entries(env).map(([k, v]) => ({ name: k, value: v })),
                logConfiguration: {
                    logDriver: "awslogs",
                    options: {
                        "awslogs-group": lgName,
                        "awslogs-region": "us-east-1",
                        "awslogs-stream-prefix": "ecs",
                    },
                },
                healthCheck: {
                    command: ["CMD-SHELL", `curl -f http://localhost:${args.port}${args.healthCheckPath} || exit 1`],
                    interval: 30,
                    timeout: 5,
                    retries: 3,
                    startPeriod: 60,
                },
            }])),
            tags: args.tags,
        }, childOpts);

        // Security group
        const sg = new aws.ec2.SecurityGroup(`${name}-sg`, {
            vpcId: args.vpcId,
            ingress: [{
                fromPort: args.port, toPort: args.port,
                protocol: "tcp", cidrBlocks: ["10.0.0.0/8"],
            }],
            egress: [{ fromPort: 0, toPort: 0, protocol: "-1", cidrBlocks: ["0.0.0.0/0"] }],
            tags: args.tags,
        }, childOpts);

        // Target group
        const tg = new aws.lb.TargetGroup(`${name}-tg`, {
            port: args.port,
            protocol: "HTTP",
            targetType: "ip",
            vpcId: args.vpcId,
            healthCheck: {
                enabled: true,
                path: args.healthCheckPath,
                healthyThreshold: 2,
                unhealthyThreshold: 3,
            },
            tags: args.tags,
        }, childOpts);

        // Listener rule
        new aws.lb.ListenerRule(`${name}-rule`, {
            listenerArn: args.albListenerArn,
            priority: Math.floor(Math.random() * 900) + 100,
            actions: [{ type: "forward", targetGroupArn: tg.arn }],
            conditions: [{
                pathPattern: { values: [args.pathPattern || `/${name}/*`] },
            }],
        }, childOpts);

        // ECS Service
        const service = new aws.ecs.Service(`${name}-service`, {
            cluster: args.clusterArn,
            taskDefinition: taskDef.arn,
            desiredCount: args.desiredCount || 2,
            launchType: "FARGATE",
            networkConfiguration: {
                subnets: args.subnetIds,
                securityGroups: [sg.id],
                assignPublicIp: false,
            },
            loadBalancers: [{
                targetGroupArn: tg.arn,
                containerName: "app",
                containerPort: args.port,
            }],
            deploymentConfiguration: {
                minimumHealthyPercent: 50,
                maximumPercent: 200,
            },
            enableExecuteCommand: true,
            tags: args.tags,
        }, childOpts);

        // Auto-scaling
        const scalingTarget = new aws.appautoscaling.Target(`${name}-scaling-target`, {
            serviceNamespace: "ecs",
            resourceId: pulumi.interpolate`service/${args.clusterArn}/${service.name}`,
            scalableDimension: "ecs:service:DesiredCount",
            minCapacity: args.minCount || 2,
            maxCapacity: args.maxCount || 20,
        }, childOpts);

        new aws.appautoscaling.Policy(`${name}-cpu-scaling`, {
            name: `${name}-cpu`,
            serviceNamespace: scalingTarget.serviceNamespace,
            resourceId: scalingTarget.resourceId,
            scalableDimension: scalingTarget.scalableDimension,
            policyType: "TargetTrackingScaling",
            targetTrackingScalingPolicyConfiguration: {
                targetValue: 70,
                predefinedMetricSpecification: { predefinedMetricType: "ECSServiceAverageCPUUtilization" },
                scaleInCooldown: 300,
                scaleOutCooldown: 60,
            },
        }, childOpts);

        this.serviceArn = service.id;
        this.targetGroupArn = tg.arn;

        this.registerOutputs({
            serviceArn: this.serviceArn,
            targetGroupArn: this.targetGroupArn,
        });
    }
}
```

---

# MASTERY CHECKLIST

## Foundation (Phase 1)
- [ ] Can explain Pulumi's state model and where state is stored
- [ ] Understand Output<T> and use .apply() and pulumi.all() confidently
- [ ] Can create and use multiple stacks for different environments
- [ ] Know how to use pulumi refresh, import, and state delete
- [ ] Can write ComponentResources with proper registerOutputs

## Core AWS (Phase 2)
- [ ] Deploy EC2 with VPC, security groups, IAM roles, user data
- [ ] Build multi-AZ VPC with NAT Gateways and Flow Logs
- [ ] Deploy Aurora RDS with Multi-AZ and encryption
- [ ] Create Lambda functions with proper IAM and DLQs
- [ ] Build complete API Gateway + Lambda REST APIs
- [ ] Deploy ECS Fargate with ALB and auto-scaling

## Intermediate (Phase 3)
- [ ] Use StackReference for cross-stack communication
- [ ] Write Dynamic Providers for custom resources
- [ ] Manage secrets with Secrets Manager and SSM
- [ ] Deploy CloudFront with ACM and Route53

## Advanced (Phase 4)
- [ ] Write CrossGuard policies for security and cost governance
- [ ] Use Pulumi Automation API to build deployment platforms
- [ ] Write meaningful infrastructure unit and integration tests
- [ ] Set up CI/CD pipelines with PR previews

## Expert (Phase 5)
- [ ] Deploy production EKS with IRSA and cluster autoscaler
- [ ] Build multi-region active-active deployments
- [ ] Set up automated drift detection and remediation
- [ ] Bulk-import existing infrastructure
- [ ] Design layered stack architectures for large organizations

---

# FURTHER RESOURCES

| Resource | URL |
|---|---|
| Pulumi Documentation | https://www.pulumi.com/docs/ |
| Pulumi Registry (all providers) | https://www.pulumi.com/registry/ |
| Pulumi Examples | https://github.com/pulumi/examples |
| Pulumi Templates | https://github.com/pulumi/templates |
| Pulumi Community Slack | https://slack.pulumi.com |
| AWS Pulumi Provider API Docs | https://www.pulumi.com/registry/packages/aws/api-docs/ |
| Pulumi AI (generate IaC from prompts) | https://www.pulumi.com/ai |

---

*Guide covers Pulumi 3.x with @pulumi/aws 6.x — last updated March 2026*
