{
  description = "tuimessenger: WhatsApp, Telegram, Slack, Instagram and Signal in one terminal app (local bridges, no Matrix server)";

  inputs.nixpkgs.url = "https://releases.nixos.org/nixpkgs/nixpkgs-26.11pre1126808.619c39f6eac5/nixexprs.tar.zst";

  outputs = { self, nixpkgs }:
    let
      # Drop x86_64-darwin because nixpkgs libsignal-ffi does not support Intel macOS.
      systems = [ "x86_64-linux" "aarch64-linux" "aarch64-darwin" ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
      # VERSION is the last release (the release job checks the tag against it). Nix builds have no git metadata, so
      # the commit goes into the version the binary prints: "v0.1.0+2ad4414".
      version = nixpkgs.lib.fileContents ./VERSION;
      rev = self.shortRev or self.dirtyShortRev or "unknown";
    in
    {
      packages = forAllSystems (pkgs: rec {
        tuimessenger = pkgs.buildGoModule {
          pname = "tuimessenger";
          inherit version;
          src = self; # tracked files only
          vendorHash = "sha256-yVu5z570qWhit6A0xPsnalqZCl1XqwipU0XJ6jCznSU=";
          nativeBuildInputs = [ pkgs.pkg-config ];
          buildInputs = [ pkgs.libsignal-ffi pkgs.zlib ];
          subPackages = [ "cmd/tuimessenger" ];
          # goolm: pure-Go olm; sqlite_fts5: full-text search in the client database; signal: Signal connector (links libsignal_ffi).
          tags = [ "goolm" "sqlite_fts5" "signal" ];
          env.CGO_ENABLED = 1;
          env.CGO_LDFLAGS = "-L${pkgs.libsignal-ffi}/lib -L${pkgs.zlib}/lib";
          ldflags = [ "-s" "-w" "-X main.version=v${version}+${rev}" ];
          doCheck = false; # CI runs the tests
          meta = {
            description = "WhatsApp, Telegram, Slack, Instagram and Signal in one terminal app";
            homepage = "https://github.com/whyyor/tuimessenger";
            license = pkgs.lib.licenses.agpl3Plus;
            mainProgram = "tuimessenger";
            platforms = systems;
          };
        };
        default = tuimessenger;
      });
    };
}
