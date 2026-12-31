/*
Copyright 2023 The Kubernetes Authors.
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package driver

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/kubernetes-sigs/aws-fsx-openzfs-csi-driver/pkg/driver/internal"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	corev1 "k8s.io/api/core/v1"
	storagev1 "k8s.io/api/storage/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/golang/mock/gomock"

	cloudMock "github.com/kubernetes-sigs/aws-fsx-openzfs-csi-driver/pkg/cloud/mocks"
	driverMocks "github.com/kubernetes-sigs/aws-fsx-openzfs-csi-driver/pkg/driver/mocks"
)

func TestNodePublishVolume(t *testing.T) {

	var (
		fsVolumeId = "fs-0a2d0632b5ff567e9"
		volumeId   = "fsvol-0efb292807cc770ff"
		dnsName    = "fs-0a2d0632b5ff567e9.fsx.us-west-2.amazonaws.com"
		volumePath = "/fsx/testVol"
		targetPath = "/target/path"
		stdVolCap  = &csi.VolumeCapability{
			AccessType: &csi.VolumeCapability_Mount{
				Mount: &csi.VolumeCapability_MountVolume{},
			},
			AccessMode: &csi.VolumeCapability_AccessMode{
				Mode: csi.VolumeCapability_AccessMode_MULTI_NODE_MULTI_WRITER,
			},
		}
	)

	testCases := []struct {
		name     string
		testFunc func(t *testing.T)
	}{
		{
			name: "success: normal filesystem nfs mount",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}
				source := fmt.Sprintf("%s:%s", dnsName, rootVolumePath)

				ctx := context.Background()
				req := &csi.NodePublishVolumeRequest{
					VolumeId: fsVolumeId,
					VolumeContext: map[string]string{
						"DNSName":      dnsName,
						"VolumePath":   rootVolumePath,
						"ResourceType": fsType,
					},
					VolumeCapability: stdVolCap,
					TargetPath:       targetPath,
				}

				mockMounter.EXPECT().MakeDir(gomock.Eq(targetPath)).Return(nil)
				mockMounter.EXPECT().IsLikelyNotMountPoint(gomock.Eq(targetPath)).Return(true, nil)
				mockMounter.EXPECT().Mount(gomock.Eq(source), gomock.Eq(targetPath), gomock.Eq("nfs"), gomock.Any()).Return(nil)
				_, err := driver.NodePublishVolume(ctx, req)
				if err != nil {
					t.Fatalf("NodePublishVolume is failed: %v", err)
				}

				mockCtl.Finish()
			},
		},
		{
			name: "success: normal volume nfs mount",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}
				source := fmt.Sprintf("%s:%s", dnsName, volumePath)

				ctx := context.Background()
				req := &csi.NodePublishVolumeRequest{
					VolumeId: volumeId,
					VolumeContext: map[string]string{
						"DNSName":      dnsName,
						"VolumePath":   volumePath,
						"ResourceType": volType,
					},
					VolumeCapability: stdVolCap,
					TargetPath:       targetPath,
				}

				mockMounter.EXPECT().MakeDir(gomock.Eq(targetPath)).Return(nil)
				mockMounter.EXPECT().IsLikelyNotMountPoint(gomock.Eq(targetPath)).Return(true, nil)
				mockMounter.EXPECT().Mount(gomock.Eq(source), gomock.Eq(targetPath), gomock.Eq("nfs"), gomock.Any()).Return(nil)
				_, err := driver.NodePublishVolume(ctx, req)
				if err != nil {
					t.Fatalf("NodePublishVolume is failed: %v", err)
				}

				mockCtl.Finish()
			},
		},
		{
			name: "success: missing volumePath for file system mount in static provisioning, default 'fsx' used",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}
				source := fmt.Sprintf("%s:%s", dnsName, rootVolumePath)

				ctx := context.Background()
				req := &csi.NodePublishVolumeRequest{
					VolumeId: fsVolumeId,
					VolumeContext: map[string]string{
						"DNSName":      dnsName,
						"ResourceType": fsType,
					},
					VolumeCapability: stdVolCap,
					TargetPath:       targetPath,
				}

				mockMounter.EXPECT().MakeDir(gomock.Eq(targetPath)).Return(nil)
				mockMounter.EXPECT().IsLikelyNotMountPoint(gomock.Eq(targetPath)).Return(true, nil)
				mockMounter.EXPECT().Mount(gomock.Eq(source), gomock.Eq(targetPath), gomock.Eq("nfs"), gomock.Any()).Return(nil)
				_, err := driver.NodePublishVolume(ctx, req)
				if err != nil {
					t.Fatalf("NodePublishVolume is failed: %v", err)
				}

				mockCtl.Finish()
			},
		},
		{
			name: "success: normal nfs mount with read only mount",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}

				source := fmt.Sprintf("%s:%s", dnsName, rootVolumePath)

				ctx := context.Background()
				req := &csi.NodePublishVolumeRequest{
					VolumeId: fsVolumeId,
					VolumeContext: map[string]string{
						"DNSName":      dnsName,
						"VolumePath":   rootVolumePath,
						"ResourceType": fsType,
					},
					VolumeCapability: stdVolCap,
					TargetPath:       targetPath,
					Readonly:         true,
				}

				mockMounter.EXPECT().MakeDir(gomock.Eq(targetPath)).Return(nil)
				mockMounter.EXPECT().IsLikelyNotMountPoint(gomock.Eq(targetPath)).Return(true, nil)
				mockMounter.EXPECT().Mount(gomock.Eq(source), gomock.Eq(targetPath), gomock.Eq("nfs"), gomock.Eq([]string{"ro"})).Return(nil)
				_, err := driver.NodePublishVolume(ctx, req)
				if err != nil {
					t.Fatalf("NodePublishVolume is failed: %v", err)
				}

				mockCtl.Finish()
			},
		},
		{
			name: "success: normal nfs mount with mount options",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}

				source := fmt.Sprintf("%s:%s", dnsName, rootVolumePath)

				ctx := context.Background()
				req := &csi.NodePublishVolumeRequest{
					VolumeId: "volumeId",
					VolumeContext: map[string]string{
						"DNSName":      dnsName,
						"VolumePath":   rootVolumePath,
						"ResourceType": fsType,
					},
					VolumeCapability: &csi.VolumeCapability{
						AccessType: &csi.VolumeCapability_Mount{
							Mount: &csi.VolumeCapability_MountVolume{
								MountFlags: []string{"nfsvers=4.1", "rsize=1048576", "wsize=1048576", "timeo=600"},
							},
						},
						AccessMode: &csi.VolumeCapability_AccessMode{
							Mode: csi.VolumeCapability_AccessMode_MULTI_NODE_MULTI_WRITER,
						},
					},
					TargetPath: targetPath,
				}

				mockMounter.EXPECT().MakeDir(gomock.Eq(targetPath)).Return(nil)
				mockMounter.EXPECT().IsLikelyNotMountPoint(gomock.Eq(targetPath)).Return(true, nil)
				mockMounter.EXPECT().Mount(gomock.Eq(source), gomock.Eq(targetPath), gomock.Eq("nfs"), gomock.Eq([]string{"nfsvers=4.1", "rsize=1048576", "wsize=1048576", "timeo=600"})).Return(nil)
				_, err := driver.NodePublishVolume(ctx, req)
				if err != nil {
					t.Fatalf("NodePublishVolume is failed: %v", err)
				}

				mockCtl.Finish()
			},
		},
		{
			name: "fail: missing volume id",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}

				ctx := context.Background()
				req := &csi.NodePublishVolumeRequest{
					VolumeContext: map[string]string{
						"DNSName":      dnsName,
						"VolumePath":   rootVolumePath,
						"ResourceType": fsType,
					},
					VolumeCapability: stdVolCap,
					TargetPath:       targetPath,
				}

				_, err := driver.NodePublishVolume(ctx, req)
				if err == nil {
					t.Fatalf("NodePublishVolume is not failed: %v", err)
				}

				mockCtl.Finish()
			},
		},
		{
			name: "fail: missing volume capability",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}

				ctx := context.Background()
				req := &csi.NodePublishVolumeRequest{
					VolumeId: "volumeId",
					VolumeContext: map[string]string{
						"DNSName":      dnsName,
						"VolumePath":   rootVolumePath,
						"ResourceType": fsType,
					},
					TargetPath: targetPath,
				}

				_, err := driver.NodePublishVolume(ctx, req)
				if err == nil {
					t.Fatalf("NodePublishVolume is not failed: %v", err)
				}

				mockCtl.Finish()
			},
		},
		{
			name: "fail: unsupported volume capability",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}

				ctx := context.Background()
				req := &csi.NodePublishVolumeRequest{
					VolumeId: fsVolumeId,
					VolumeContext: map[string]string{
						"DNSName":      dnsName,
						"VolumePath":   rootVolumePath,
						"ResourceType": fsType,
					},
					VolumeCapability: &csi.VolumeCapability{
						AccessType: &csi.VolumeCapability_Mount{
							Mount: &csi.VolumeCapability_MountVolume{},
						},
						AccessMode: &csi.VolumeCapability_AccessMode{
							Mode: csi.VolumeCapability_AccessMode_SINGLE_NODE_READER_ONLY,
						},
					},
					TargetPath: targetPath,
				}

				_, err := driver.NodePublishVolume(ctx, req)
				if err == nil {
					t.Fatalf("NodePublishVolume is not failed: %v", err)
				}

				mockCtl.Finish()
			},
		},
		{
			name: "fail: missing dns name",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}

				ctx := context.Background()
				req := &csi.NodePublishVolumeRequest{
					VolumeId: fsVolumeId,
					VolumeContext: map[string]string{
						"VolumePath":   rootVolumePath,
						"ResourceType": fsType,
					},
					VolumeCapability: stdVolCap,
					TargetPath:       targetPath,
				}

				_, err := driver.NodePublishVolume(ctx, req)
				if err == nil {
					t.Fatalf("NodePublishVolume is not failed: %v", err)
				}

				mockCtl.Finish()
			},
		},
		{
			name: "fail: invalid volume type",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}

				ctx := context.Background()
				req := &csi.NodePublishVolumeRequest{
					VolumeId: fsVolumeId,
					VolumeContext: map[string]string{
						"DNSName":      dnsName,
						"VolumePath":   rootVolumePath,
						"ResourceType": "voolume",
					},
					VolumeCapability: stdVolCap,
					TargetPath:       targetPath,
				}

				_, err := driver.NodePublishVolume(ctx, req)
				if err == nil {
					t.Fatalf("NodePublishVolume is not failed: %v", err)
				}

				mockCtl.Finish()
			},
		},
		{
			name: "fail: missing volumePath when mounting volume",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}

				ctx := context.Background()
				req := &csi.NodePublishVolumeRequest{
					VolumeId: volumeId,
					VolumeContext: map[string]string{
						"DNSName":      dnsName,
						"ResourceType": volType,
					},
					VolumeCapability: stdVolCap,
					TargetPath:       targetPath,
				}

				_, err := driver.NodePublishVolume(ctx, req)
				if err == nil {
					t.Fatalf("NodePublishVolume is not failed: %v", err)
				}

				mockCtl.Finish()
			},
		},
		{
			name: "fail: invalid volumePath when mounting a file system",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}

				ctx := context.Background()
				req := &csi.NodePublishVolumeRequest{
					VolumeId: fsVolumeId,
					VolumeContext: map[string]string{
						"DNSName":      dnsName,
						"VolumePath":   volumePath,
						"ResourceType": fsType,
					},
					VolumeCapability: stdVolCap,
					TargetPath:       targetPath,
				}

				_, err := driver.NodePublishVolume(ctx, req)
				if err == nil {
					t.Fatalf("NodePublishVolume is not failed: %v", err)
				}

				mockCtl.Finish()
			},
		},
		{
			name: "fail: missing target path",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}

				ctx := context.Background()
				req := &csi.NodePublishVolumeRequest{
					VolumeId: fsVolumeId,
					VolumeContext: map[string]string{
						"DNSName":      dnsName,
						"VolumePath":   rootVolumePath,
						"ResourceType": fsType,
					},
					VolumeCapability: stdVolCap,
				}

				_, err := driver.NodePublishVolume(ctx, req)
				if err == nil {
					t.Fatalf("NodePublishVolume is not failed: %v", err)
				}

				mockCtl.Finish()
			},
		},
		{
			name: "fail: mounter failed to MakeDir",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}

				ctx := context.Background()
				req := &csi.NodePublishVolumeRequest{
					VolumeId: fsVolumeId,
					VolumeContext: map[string]string{
						"DNSName":      dnsName,
						"VolumePath":   rootVolumePath,
						"ResourceType": fsType,
					},
					VolumeCapability: stdVolCap,
					TargetPath:       targetPath,
				}

				err := fmt.Errorf("failed to MakeDir")
				mockMounter.EXPECT().MakeDir(gomock.Eq(targetPath)).Return(err)

				_, err = driver.NodePublishVolume(ctx, req)
				if err == nil {
					t.Fatalf("NodePublishVolume is not failed: %v", err)
				}

				mockCtl.Finish()
			},
		},
		{
			name: "fail: mounter failed to Mount",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}

				ctx := context.Background()
				req := &csi.NodePublishVolumeRequest{
					VolumeId: fsVolumeId,
					VolumeContext: map[string]string{
						"DNSName":      dnsName,
						"VolumePath":   rootVolumePath,
						"ResourceType": fsType,
					},
					VolumeCapability: stdVolCap,
					TargetPath:       targetPath,
				}

				source := fmt.Sprintf("%s:%s", dnsName, rootVolumePath)
				err := fmt.Errorf("failed to Mount")
				mockMounter.EXPECT().MakeDir(gomock.Eq(targetPath)).Return(nil)
				mockMounter.EXPECT().IsLikelyNotMountPoint(gomock.Eq(targetPath)).Return(true, nil)
				mockMounter.EXPECT().Mount(gomock.Eq(source), gomock.Eq(targetPath), gomock.Eq("nfs"), gomock.Any()).Return(err)

				_, err = driver.NodePublishVolume(ctx, req)
				if err == nil {
					t.Fatalf("NodePublishVolume is not failed: %v", err)
				}

				mockCtl.Finish()
			},
		},
		{
			name: "fail: another operation in-flight on given volumeId",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}

				ctx := context.Background()
				req := &csi.NodePublishVolumeRequest{
					VolumeId: volumeId,
					VolumeContext: map[string]string{
						"DNSName":      dnsName,
						"ResourceType": volType,
					},
					VolumeCapability: stdVolCap,
					TargetPath:       targetPath,
				}

				driver.inFlight.Insert(volumeId + targetPath)

				_, err := driver.NodePublishVolume(ctx, req)
				expectErr(t, err, codes.Aborted)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, tc.testFunc)
	}
}

func TestNodeUnpublishVolume(t *testing.T) {

	var (
		targetPath = "/target/path"
		volumeId   = "fsvol-0efb292807cc770ff"
	)

	testCases := []struct {
		name     string
		testFunc func(t *testing.T)
	}{
		{
			name: "success: normal",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}

				ctx := context.Background()
				req := &csi.NodeUnpublishVolumeRequest{
					VolumeId:   volumeId,
					TargetPath: targetPath,
				}

				mockMounter.EXPECT().IsLikelyNotMountPoint(gomock.Eq(targetPath)).Return(false, nil)
				mockMounter.EXPECT().Unmount(gomock.Eq(targetPath)).Return(nil)

				_, err := driver.NodeUnpublishVolume(ctx, req)
				if err != nil {
					t.Fatalf("NodeUnpublishVolume is failed: %v", err)
				}
			},
		},
		{
			name: "success: target already unmounted",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}

				ctx := context.Background()
				req := &csi.NodeUnpublishVolumeRequest{
					VolumeId:   volumeId,
					TargetPath: targetPath,
				}

				mockMounter.EXPECT().IsLikelyNotMountPoint(gomock.Eq(targetPath)).Return(true, nil)

				_, err := driver.NodeUnpublishVolume(ctx, req)
				if err != nil {
					t.Fatalf("NodeUnpublishVolume is failed: %v", err)
				}
			},
		},
		{
			name: "fail: targetPath is missing",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}

				ctx := context.Background()
				req := &csi.NodeUnpublishVolumeRequest{
					VolumeId: "volumeId",
				}

				_, err := driver.NodeUnpublishVolume(ctx, req)
				if err == nil {
					t.Fatalf("NodeUnpublishVolume is not failed: %v", err)
				}
			},
		},
		{
			name: "fail: mounter failed to umount",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}

				ctx := context.Background()
				req := &csi.NodeUnpublishVolumeRequest{
					VolumeId:   volumeId,
					TargetPath: targetPath,
				}

				mockMounter.EXPECT().IsLikelyNotMountPoint(gomock.Eq(targetPath)).Return(false, nil)
				mountErr := fmt.Errorf("unmount failed")
				mockMounter.EXPECT().Unmount(gomock.Eq(targetPath)).Return(mountErr)

				_, err := driver.NodeUnpublishVolume(ctx, req)
				if err == nil {
					t.Fatalf("NodeUnpublishVolume is not failed: %v", err)
				}
			},
		},
		{
			name: "fail: another operation in-flight on given volumeId",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}

				ctx := context.Background()
				req := &csi.NodeUnpublishVolumeRequest{
					VolumeId:   volumeId,
					TargetPath: targetPath,
				}

				driver.inFlight.Insert(volumeId + targetPath)

				_, err := driver.NodeUnpublishVolume(ctx, req)
				expectErr(t, err, codes.Aborted)
			},
		},
		{
			name: "success: same volume different target path not blocked",
			testFunc: func(t *testing.T) {
				mockCtl := gomock.NewController(t)
				defer mockCtl.Finish()

				mockMetadata := cloudMock.NewMockMetadataService(mockCtl)
				mockMounter := driverMocks.NewMockMounter(mockCtl)

				driver := &nodeService{
					metadata: mockMetadata,
					mounter:  mockMounter,
					inFlight: internal.NewInFlight(),
				}

				ctx := context.Background()
				otherTargetPath := "/target/path-other"
				req := &csi.NodeUnpublishVolumeRequest{
					VolumeId:   volumeId,
					TargetPath: targetPath,
				}

				// Another pod's operation on the same volume but a different target
				// path is in-flight; this must not block this request.
				driver.inFlight.Insert(volumeId + otherTargetPath)

				mockMounter.EXPECT().IsLikelyNotMountPoint(gomock.Eq(targetPath)).Return(false, nil)
				mockMounter.EXPECT().Unmount(gomock.Eq(targetPath)).Return(nil)

				_, err := driver.NodeUnpublishVolume(ctx, req)
				if err != nil {
					t.Fatalf("NodeUnpublishVolume is failed: %v", err)
				}
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, tc.testFunc)
	}
}

func TestRemoveNotReadyTaint(t *testing.T) {
	const nodeName = "test-node-123"
	taint := corev1.Taint{
		Key:    AgentNotReadyNodeTaintKey,
		Effect: corev1.TaintEffectNoSchedule,
	}
	taintedNode := &corev1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: nodeName},
		Spec:       corev1.NodeSpec{Taints: []corev1.Taint{taint}},
	}
	registeredCSINode := &storagev1.CSINode{
		ObjectMeta: metav1.ObjectMeta{Name: nodeName},
		Spec: storagev1.CSINodeSpec{
			Drivers: []storagev1.CSINodeDriver{
				{Name: "another-driver"},
				{Name: DriverName},
			},
		},
	}
	testCases := []struct {
		name             string
		unsetNodeName    bool
		objects          []runtime.Object
		clientErr        error
		react            func(*fake.Clientset)
		wantErr          string
		wantPatch        bool
		wantTaintPresent bool
		wantTaintRemoved bool
	}{
		{
			name:          "missing CSI_NODE_NAME",
			unsetNodeName: true,
		},
		{
			name:      "failed to setup k8s client",
			clientErr: fmt.Errorf("Failed setup!"),
		},
		{
			name: "failed to get node",
			react: func(client *fake.Clientset) {
				client.PrependReactor("get", "nodes", func(k8stesting.Action) (bool, runtime.Object, error) {
					return true, nil, fmt.Errorf("Failed to get node!")
				})
			},
			wantErr: "Failed to get node!",
		},
		{
			name: "no taints to remove",
			objects: []runtime.Object{
				&corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: nodeName}},
			},
		},
		{
			name: "failed to get CSINode",
			objects: []runtime.Object{
				taintedNode.DeepCopy(),
			},
			wantErr:          "failed to get CSINode",
			wantTaintPresent: true,
		},
		{
			name: "driver not yet registered",
			objects: []runtime.Object{
				taintedNode.DeepCopy(),
				&storagev1.CSINode{
					ObjectMeta: metav1.ObjectMeta{Name: nodeName},
					Spec: storagev1.CSINodeSpec{
						Drivers: []storagev1.CSINodeDriver{{Name: "another-driver"}},
					},
				},
			},
			wantErr:          "not yet listed in CSINode",
			wantTaintPresent: true,
		},
		{
			name: "forbidden CSINode",
			objects: []runtime.Object{
				taintedNode.DeepCopy(),
			},
			react: func(client *fake.Clientset) {
				client.PrependReactor("get", "csinodes", func(k8stesting.Action) (bool, runtime.Object, error) {
					return true, nil, apierrors.NewForbidden(
						schema.GroupResource{Group: "storage.k8s.io", Resource: "csinodes"},
						nodeName,
						fmt.Errorf("forbidden"),
					)
				})
			},
			wantErr:          "failed to get CSINode",
			wantTaintPresent: true,
		},
		{
			name: "failed to patch node",
			objects: []runtime.Object{
				taintedNode.DeepCopy(),
				registeredCSINode.DeepCopy(),
			},
			react: func(client *fake.Clientset) {
				client.PrependReactor("patch", "nodes", func(k8stesting.Action) (bool, runtime.Object, error) {
					return true, nil, fmt.Errorf("Failed to patch node!")
				})
			},
			wantErr:          "Failed to patch node!",
			wantPatch:        true,
			wantTaintPresent: true,
		},
		{
			name: "success after driver registration",
			objects: []runtime.Object{
				taintedNode.DeepCopy(),
				registeredCSINode.DeepCopy(),
			},
			wantPatch:        true,
			wantTaintRemoved: true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.unsetNodeName {
				t.Setenv("CSI_NODE_NAME", "")
			} else {
				t.Setenv("CSI_NODE_NAME", nodeName)
			}
			client := fake.NewSimpleClientset(tc.objects...)
			if tc.react != nil {
				tc.react(client)
			}
			k8sClientGetter := func() (kubernetes.Interface, error) {
				if tc.unsetNodeName {
					t.Fatalf("Unexpected call to k8s client getter")
				}
				if tc.clientErr != nil {
					return nil, tc.clientErr
				}
				return client, nil
			}
			result := removeNotReadyTaint(k8sClientGetter)

			if tc.wantErr == "" {
				if result != nil {
					t.Fatalf("Expected no error, got %v", result)
				}
			} else if result == nil || !strings.Contains(result.Error(), tc.wantErr) {
				t.Fatalf("Expected error containing %q, got %v", tc.wantErr, result)
			}

			patched := false
			for _, action := range client.Actions() {
				if action.GetVerb() == "patch" && action.GetResource().Resource == "nodes" {
					patched = true
				}
			}
			if patched != tc.wantPatch {
				t.Errorf("Node patched = %t, want %t", patched, tc.wantPatch)
			}

			if tc.wantTaintPresent || tc.wantTaintRemoved {
				node, err := client.CoreV1().Nodes().Get(context.Background(), nodeName, metav1.GetOptions{})
				if err != nil {
					t.Fatalf("Failed to get node after taint removal: %v", err)
				}
				hasTaint := false
				for _, got := range node.Spec.Taints {
					if got.Key == AgentNotReadyNodeTaintKey {
						hasTaint = true
					}
				}
				if tc.wantTaintPresent && !hasTaint {
					t.Errorf("Expected taint %q to remain on node", AgentNotReadyNodeTaintKey)
				}
				if tc.wantTaintRemoved && hasTaint {
					t.Errorf("Expected taint %q to be removed from node", AgentNotReadyNodeTaintKey)
				}
			}
		})
	}
}

func expectErr(t *testing.T, actualErr error, expectedCode codes.Code) {
	if actualErr == nil {
		t.Fatalf("Expected error code %d but got no error", expectedCode)
	}

	errStatus, ok := status.FromError(actualErr)
	if !ok {
		t.Fatalf("Failed to get error status code from error: %v", actualErr)
	}

	if errStatus.Code() != expectedCode {
		t.Fatalf("Expected error code %d, got %d message %s", expectedCode, errStatus.Code(), errStatus.Message())
	}
}

func TestTryRemoveNotReadyTaintUntilSucceed(t *testing.T) {
	{
		i := 0
		tryRemoveNotReadyTaintUntilSucceed(time.Millisecond, 4*time.Millisecond, func() error {
			i++
			if i < 3 {
				return errors.New("test")
			}

			return nil
		})

		if i != 3 {
			t.Fatalf("unexpected result")
		}
	}
	{
		i := 0
		tryRemoveNotReadyTaintUntilSucceed(time.Millisecond, 4*time.Millisecond, func() error {
			i++
			return nil
		})

		if i != 1 {
			t.Fatalf("unexpected result")
		}
	}
}
