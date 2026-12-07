{ buildGoModule, lib }:
buildGoModule {
  pname = "meissa-tools";
  version = (lib.importJSON ../.release-please-manifest.json).go or "0.0.0";
  src = lib.fileset.toSource { root = ./.; fileset = ./.; };
  vendorHash = "sha256-J8YWm93DE60T3Us7+em4D/QAp1sClub8O4Gs97b07jM=";
  subPackages = [ "cmd/code-shape-gate" "cmd/design-ledger-gate" "cmd/dl-claim" "cmd/dl-list" "cmd/dl-reconcile" "cmd/length-gate" "cmd/ref-gate" "cmd/refresh-nix-hashes" ];
  env.CGO_ENABLED = "0";
  ldflags = [ "-s" "-w" ];
  doCheck = false;
}
