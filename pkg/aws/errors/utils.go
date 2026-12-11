// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package errors

import (
	"errors"

	"github.com/aws/smithy-go"
	"github.com/gardener/machine-controller-manager/pkg/util/provider/machinecodes/codes"
)

// GetMCMErrorCode takes an error code returned by EC2API calls and returns it's corresponding MCM error code
// AWS error codes taken from https://docs.aws.amazon.com/ec2/latest/devguide/errors-overview.html. Error codes in this function needs to be relooked every time the AWS SDK is bumped
func GetMCMErrorCode(err error) codes.Code {
	var awsErr smithy.APIError
	if errors.As(err, &awsErr) {
		switch awsErr.ErrorCode() {
		case InsufficientCapacity,
			InsufficientAddressCapacity,
			InsufficientInstanceCapacity,
			InsufficientVolumeCapacity,
			InsufficientFreeAddressesInSubnet,
			InstanceLimitExceeded,
			VcpuLimitExceeded,
			VolumeLimitExceeded,
			MaxIOPSLimitExceeded,
			RouteLimitExceeded,
			InsufficientCapacityOnHost,
			InsufficientHostCapacity,
			Unsupported:
			return codes.ResourceExhausted
		case string(InstanceIDNotFound),
			InvalidAMIIDNotFound:
			return codes.NotFound
		case AuthFailure,
			InvalidClientTokenId:
			return codes.Unauthenticated
		case UnauthorizedOperation,
			Blocked:
			return codes.PermissionDenied
		}
	}
	return codes.Internal
}

// IsInstanceIDNotFound checks if the provider returned an InstanceIDNotFound error
func IsInstanceIDNotFound(err error) bool {
	var awsErr smithy.APIError
	if errors.As(err, &awsErr) {
		return awsErr.ErrorCode() == string(InstanceIDNotFound)
	}
	return false
}
