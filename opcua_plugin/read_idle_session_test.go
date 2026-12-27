// Copyright 2025 UMH Systems GmbH
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package opcua_plugin

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A machine that stands still sends no data change. The server then answers a publish request only with its keep-alive, and that answer (with the
// publish request that follows it) is all that keeps the session alive. With the library's 3000 x 100 ms = 300 s and a session of 10 s the
// session ended at every pause: the client transferred the subscription, ReadBatch closed the client (B20) and everything was built anew, about
// 190 times an hour on a quiet machine.
var _ = Describe("the keep-alive of the subscription", Label("idle-session"), func() {
	keepAlive := func(sessionTimeoutMs int) time.Duration {
		p := subscriptionParameters(sessionTimeoutMs)
		return time.Duration(p.MaxKeepAliveCount) * p.Interval
	}
	for _, ms := range []int{1000, 10000, 30000, 60000, 1200000} {
		It("comes at least three times within the session: "+(time.Duration(ms)*time.Millisecond).String(), func() {
			Expect(keepAlive(ms)).To(BeNumerically(">", 0))
			Expect(3 * keepAlive(ms)).To(BeNumerically("<=", time.Duration(ms)*time.Millisecond))
		})
	}
	It("follows the plugin's own session timeout when none is set", func() {
		Expect(keepAlive(0)).To(BeNumerically(">", 0))
		Expect(3 * keepAlive(0)).To(BeNumerically("<=", SessionTimeout))
	})
	It("is never slower than the library's default", func() {
		Expect(keepAlive(24 * 3600 * 1000)).To(Equal(300 * time.Second))
	})
	It("TWIN: the publishing interval and the lifetime stay, the lifetime is at least three keep-alives", func() {
		for _, ms := range []int{0, 10000, 24 * 3600 * 1000} {
			p := subscriptionParameters(ms)
			Expect(p.Interval).To(Equal(100 * time.Millisecond))
			Expect(p.LifetimeCount).To(BeNumerically(">=", 3*p.MaxKeepAliveCount))
		}
	})
})
