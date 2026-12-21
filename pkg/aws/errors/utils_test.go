// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package errors

import (
	"testing"

	"github.com/aws/smithy-go"
	"github.com/gardener/machine-controller-manager/pkg/util/provider/machinecodes/codes"
	. "github.com/onsi/gomega"
)

type input struct {
	inputError   error
	expectedCode codes.Code
}

func TestGetMCMErrorCode(t *testing.T) {
	table := []input{
		// ResourceExhausted
		{inputError: &smithy.GenericAPIError{Code: "InsufficientCapacity"}, expectedCode: codes.ResourceExhausted},
		{inputError: &smithy.GenericAPIError{Code: "InsufficientAddressCapacity"}, expectedCode: codes.ResourceExhausted},
		{inputError: &smithy.GenericAPIError{Code: "InsufficientInstanceCapacity"}, expectedCode: codes.ResourceExhausted},
		{inputError: &smithy.GenericAPIError{Code: "InsufficientVolumeCapacity"}, expectedCode: codes.ResourceExhausted},
		{inputError: &smithy.GenericAPIError{Code: "InsufficientFreeAddressesInSubnet"}, expectedCode: codes.ResourceExhausted},
		{inputError: &smithy.GenericAPIError{Code: "InstanceLimitExceeded"}, expectedCode: codes.ResourceExhausted},
		{inputError: &smithy.GenericAPIError{Code: "VcpuLimitExceeded"}, expectedCode: codes.ResourceExhausted},
		{inputError: &smithy.GenericAPIError{Code: "VolumeLimitExceeded"}, expectedCode: codes.ResourceExhausted},
		{inputError: &smithy.GenericAPIError{Code: "MaxIOPSLimitExceeded"}, expectedCode: codes.ResourceExhausted},
		{inputError: &smithy.GenericAPIError{Code: "RouteLimitExceeded"}, expectedCode: codes.ResourceExhausted},
		{inputError: &smithy.GenericAPIError{Code: "InsufficientCapacityOnHost"}, expectedCode: codes.ResourceExhausted},
		{inputError: &smithy.GenericAPIError{Code: "InsufficientHostCapacity"}, expectedCode: codes.ResourceExhausted},
		{inputError: &smithy.GenericAPIError{Code: "Unsupported"}, expectedCode: codes.ResourceExhausted},
		// NotFound
		{inputError: &smithy.GenericAPIError{Code: "InvalidInstanceID.NotFound"}, expectedCode: codes.NotFound},
		{inputError: &smithy.GenericAPIError{Code: "InvalidAMIID.NotFound"}, expectedCode: codes.NotFound},
		// Unauthenticated
		{inputError: &smithy.GenericAPIError{Code: "AuthFailure"}, expectedCode: codes.Unauthenticated},
		{inputError: &smithy.GenericAPIError{Code: "InvalidClientTokenId"}, expectedCode: codes.Unauthenticated},
		// PermissionDenied
		{inputError: &smithy.GenericAPIError{Code: "UnauthorizedOperation"}, expectedCode: codes.PermissionDenied},
		{inputError: &smithy.GenericAPIError{Code: "Blocked"}, expectedCode: codes.PermissionDenied},
		// Internal (fallback)
		{inputError: &smithy.GenericAPIError{Code: "SomeOtherError"}, expectedCode: codes.Internal},
		{inputError: &smithy.GenericAPIError{Code: "unknown error"}, expectedCode: codes.Internal},
	}
	g := NewWithT(t)
	for _, entry := range table {
		g.Expect(GetMCMErrorCode(entry.inputError)).To(Equal(entry.expectedCode))
	}
}
