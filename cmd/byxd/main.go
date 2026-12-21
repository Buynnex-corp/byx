// Portions of this file derive from application templates of Cosmos EVM evmd (Apache-2.0).
// Modified for BYX. See NOTICE and THIRD_PARTY_NOTICES.md.

package main

import (
	"fmt"
	"os"

	clienthelpers "cosmossdk.io/client/v2/helpers"
	svrcmd "github.com/cosmos/cosmos-sdk/server/cmd"

	"github.com/buynnex-corp/byx/app"
	"github.com/buynnex-corp/byx/cmd/byxd/cmd"
)

func main() {
	rootCmd := cmd.NewRootCmd()
	if err := svrcmd.Execute(rootCmd, clienthelpers.EnvPrefix, app.DefaultNodeHome); err != nil {
		fmt.Fprintln(rootCmd.OutOrStderr(), err)
		os.Exit(1)
	}
}
