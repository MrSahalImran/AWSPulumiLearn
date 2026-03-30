// package main

// import (
// 	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/s3"
// 	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
// )

// func main() {
// 	pulumi.Run(func(ctx *pulumi.Context) error {
// 		bucket, err := s3.NewBucket(ctx, "this-is-test-pulumi-bkt", &s3.BucketArgs{
// 			Tags: pulumi.StringMap{
// 				"Environment": pulumi.String("dev"),
// 				"ManagedBy":   pulumi.String("pulumi"),
// 				"lab":         pulumi.String("lab01"),
// 			},
// 		})

// 		if err != nil {
// 			return err
// 		}

// 		_, err = s3.NewBucketVersioningV2(ctx, "this-is-test-pulumi-bkt-versioning", &s3.BucketVersioningV2Args{
// 			Bucket: bucket.Bucket,
// 			VersioningConfiguration: &s3.BucketVersioningV2VersioningConfigurationArgs{
// 				Status: pulumi.String("Enabled"),
// 			},
// 		})

// 		if err != nil {
// 			return err
// 		}

// 		ctx.Export("bucketName", bucket.Bucket)
// 		ctx.Export("bucketArn", bucket.Arn)

// 		return nil
// 	})
// }

package main

import (
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/s3"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		bucket, err := s3.NewBucket(ctx, "testabcd-bkt", &s3.BucketArgs{
			Tags: pulumi.StringMap{
				"Env": pulumi.String("dev"),
			},
		})

		if err != nil {
			return err
		}

		_, err = s3.NewBucketVersioningV2(ctx, "testabch-bkt-versioning", &s3.BucketVersioningV2Args{
			Bucket: bucket.Bucket,
			VersioningConfiguration: s3.BucketVersioningV2VersioningConfigurationArgs{
				Status: pulumi.String("Enabled"),
			},
		})

		return nil
	})
}
