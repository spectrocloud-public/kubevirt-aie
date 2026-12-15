/*
 * This file is part of the KubeVirt project
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 * Copyright The KubeVirt Authors.
 *
 */

package virthandler

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/mock/gomock"

	diskutils "kubevirt.io/kubevirt/pkg/ephemeral-disk-utils"
	"kubevirt.io/kubevirt/pkg/safepath"
	"kubevirt.io/kubevirt/pkg/virt-handler/isolation"
)

var _ = Describe("prepareVFIO", func() {
	var (
		res        *isolation.MockIsolationResult
		controller *BaseController
	)

	BeforeEach(func() {
		res = isolation.NewMockIsolationResult(gomock.NewController(GinkgoT()))
		controller = &BaseController{}
	})

	mountRootOf := func(dir string) *safepath.Path {
		root, err := safepath.JoinAndResolveWithRelativeRoot(dir)
		Expect(err).ToNot(HaveOccurred())
		return root
	}

	It("chowns VFIO cdevs exposed under the devices directory", func() {
		tempDir := GinkgoT().TempDir()
		vfioDir := filepath.Join(tempDir, "dev", "vfio")
		devicesDir := filepath.Join(vfioDir, "devices")
		Expect(os.MkdirAll(devicesDir, 0777)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(vfioDir, "vfio"), nil, 0666)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(devicesDir, "vfio1"), nil, 0600)).To(Succeed())
		mountRoot := mountRootOf(tempDir)
		res.EXPECT().MountRoot().Return(mountRoot, nil)

		originalOwnershipManager := diskutils.DefaultOwnershipManager
		DeferCleanup(func() {
			diskutils.DefaultOwnershipManager = originalOwnershipManager
		})
		ownershipManager := diskutils.NewMockOwnershipManagerInterface(gomock.NewController(GinkgoT()))
		diskutils.DefaultOwnershipManager = ownershipManager

		vfioBasePath, err := mountRoot.AppendAndResolveWithRelativeRoot("dev", "vfio")
		Expect(err).ToNot(HaveOccurred())
		devicesPath, err := safepath.JoinNoFollow(vfioBasePath, "devices")
		Expect(err).ToNot(HaveOccurred())
		cdevPath, err := safepath.JoinNoFollow(devicesPath, "vfio1")
		Expect(err).ToNot(HaveOccurred())
		ownershipManager.EXPECT().SetFileOwnership(gomock.Any()).DoAndReturn(func(path *safepath.Path) error {
			Expect(path.String()).To(Equal(cdevPath.String()))
			return nil
		})

		Expect(controller.prepareVFIO(res)).To(Succeed())
	})
})
