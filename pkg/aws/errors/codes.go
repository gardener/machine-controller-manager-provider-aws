// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package errors

import ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"

// See https://docs.aws.amazon.com/AWSEC2/latest/APIReference/errors-overview.html# for more information on the various error codes
// returned by the amazon EC2 API
const (

	// InstanceLimitExceeded is returned when you've reached the limit on the number of instances you can run concurrently.
	// This error can occur if you are launching an instance or if you are creating a Capacity Reservation.
	// Capacity Reservations count towards your On-Demand Instance limits.
	// If your request fails due to limit constraints, increase your On-Demand Instance limit for the required instance type and try again.
	InstanceLimitExceeded = "InstanceLimitExceeded"

	// VcpuLimitExceeded is returned when you've reached the limit on the number of vCPUs (virtual processing units)
	// assigned to the running instances in your account. You are limited to running one or more On-Demand instances in an AWS account,
	// and Amazon EC2 measures usage towards each limit based on the total number of vCPUs that are assigned to the running
	// On-Demand instances in your AWS account. If your request fails due to limit constraints, increase your On-Demand instance limits and try again.
	VcpuLimitExceeded = "VcpuLimitExceeded"

	// MaxIOPSLimitExceeded is returned when you've reached the limit on your IOPS usage for that AWS Region.
	// For more information, see Amazon EBS quotas (https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ebs-resource-quotas.html)
	MaxIOPSLimitExceeded = "MaxIOPSLimitExceeded"

	// VolumeLimitExceeded is returned when you've reached the limit on your Amazon EBS volume storage.
	// For more information, see Amazon EBS quotas (https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ebs-resource-quotas.html).
	VolumeLimitExceeded = "VolumeLimitExceeded"

	// InsufficientAddressCapacity is retured when AWS does not have enough available addresses to satisfy your minimum request.
	// Reduce the number of addresses you are requesting or wait for additional capacity to become available.
	InsufficientAddressCapacity = "InsufficientAddressCapacity"

	// InsufficientCapacity is returned when there is not enough capacity to fulfill your import instance request.
	// You can wait for additional capacity to become available.
	InsufficientCapacity = "InsufficientCapacity"

	// InsufficientInstanceCapacity is returned when there is not enough capacity to fulfill your request.
	// This error can occur if you launch a new instance, restart a stopped instance, create a new Capacity Reservation, or modify an existing Capacity Reservation.
	// Reduce the number of instances in your request, or wait for additional capacity to become available.
	// You can also try launching an instance by selecting different instance types (which you can resize at a later stage).
	// The returned message might also give specific guidance about how to solve the problem.
	InsufficientInstanceCapacity = "InsufficientInstanceCapacity"

	// InsufficientVolumeCapacity is returned when there is not enough capacity to fulfill your EBS volume provision request.
	// You can try to provision a different volume type, EBS volume in a different availability zone, or you can wait for additional capacity to become available.
	InsufficientVolumeCapacity = "InsufficientVolumeCapacity"

	// InsufficientFreeAddressesInSubnet is returned when the specified subnet does not contain enough free private IP addresses
	// to fulfill your request.
	InsufficientFreeAddressesInSubnet = "InsufficientFreeAddressesInSubnet"

	// RouteLimitExceeded is returned when you've reached the limit on the number of routes that you can add to a route table.
	RouteLimitExceeded = "RouteLimitExceeded"

	// InstanceIDNotFound is returned when the specified instance does not exist. This error might occur because the ID of a recently created instance has not propagated through the system.
	// For more information, see Eventual consistency(https://docs.aws.amazon.com/AWSEC2/latest/APIReference/query-api-troubleshooting.html#eventual-consistency).
	InstanceIDNotFound = ec2types.UnsuccessfulInstanceCreditSpecificationErrorCodeInstanceNotFound

	// Unsupported is returned when the specified request is unsupported. For example, you might be trying to launch an instance in an
	// Availability Zone that currently has constraints on that instance type. The returned message provides details of the unsupported request.
	Unsupported = "Unsupported"

	// AuthFailure is returned when the provided credentials could not be validated.
	AuthFailure = "AuthFailure"

	// InvalidClientTokenId is returned when the X.509 certificate or credentials provided do not exist in the CSPs records.
	InvalidClientTokenId = "InvalidClientTokenId"

	// UnauthorizedOperation is returned when the caller is not authorized to perform the specified operation.
	// Check your IAM policies, and ensure that you are using the correct credentials
	UnauthorizedOperation = "UnauthorizedOperation"

	// InsufficientCapacityOnHost is returned if there is not enough capacity on the Dedicated Host to launch or start the instance.
	InsufficientCapacityOnHost = "InsufficientCapacityOnHost"

	// InsufficientHostCapacity is returned if there is not enough capacity to fulfill your Dedicated Host request.
	// Reduce the number of Dedicated Hosts in your request, or wait for additional capacity to become available.
	InsufficientHostCapacity = "InsufficientHostCapacity"

	// InvalidAMIIDNotFound is retirned if the specified AMI doesn't exist.
	// Check the AMI ID, and ensure that you specify the AWS Region in which the AMI is located, if it's not in the default Region.
	// This error might also occur if you specified an incorrect kernel ID when launching an instance.
	// This error might also occur if the AMI doesn't meet your Allowed AMIs criteria. To use this AMI, you must change the Allowed AMIs criteria.
	InvalidAMIIDNotFound = "InvalidAMIID.NotFound"

	// Blocked is returned if Your account is currently blocked
	Blocked = "Blocked"
)
