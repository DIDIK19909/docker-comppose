/*
   Copyright 2020 Docker Compose CLI authors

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

package compose

import (
	"testing"

	"go.uber.org/mock/gomock"
	"gotest.tools/v3/assert"

	"github.com/docker/compose/v5/pkg/mocks"
)

// insecureRegistriesLoader is implemented by the OCI remote loader; used to
// observe which registries a loader will contact over plain HTTP.
type insecureRegistriesLoader interface {
	InsecureRegistries() []string
}

// TestRemoteLoaders_PropagatesInsecureRegistries guards docker/compose#13824:
// the OCI loader returned by remoteLoaders must carry the --insecure-registry
// values. This loader backs the ToModel re-load that `up` runs (via
// checksForRemoteStack) to prompt for interpolation variables; dropping the
// flag here made `docker compose -f oci://localhost:5000/... up` fail against
// an insecure registry unless --yes was passed.
func TestRemoteLoaders_PropagatesInsecureRegistries(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	// remoteLoaders only stores dockerCli in the loaders; it never calls it,
	// so a bare mock with no expectations is sufficient.
	dockerCli := mocks.NewMockCli(ctrl)

	o := &ProjectOptions{insecureRegistries: []string{"localhost:5000"}}

	var got []string
	found := false
	for _, l := range o.remoteLoaders(dockerCli) {
		if oci, ok := l.(insecureRegistriesLoader); ok {
			found = true
			got = oci.InsecureRegistries()
		}
	}

	assert.Assert(t, found, "remoteLoaders returned no OCI loader")
	assert.DeepEqual(t, []string{"localhost:5000"}, got)
}

// TestOCIOptions_PropagatesInsecureRegistries covers the shared helper that
// both OCI load paths (LoadProject and remoteLoaders) rely on.
func TestOCIOptions_PropagatesInsecureRegistries(t *testing.T) {
	o := &ProjectOptions{insecureRegistries: []string{"localhost:5000", "registry.test:443"}}
	assert.DeepEqual(t, []string{"localhost:5000", "registry.test:443"}, o.ociOptions().InsecureRegistries)
}
