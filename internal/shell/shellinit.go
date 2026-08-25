package shell

import (
	"fmt"
	"strings"
)

const bashInitTemplate = `# styx shell-init bash
styx() {
  case "$1" in
    on)
      eval "$(command styx env --export)"
      command styx status ;;
    off)
      eval "$(command styx off)" ;;
    run)
      shift
      [ "$1" = "--" ] && shift
      eval "$(command styx env --export)"
      "$@"
      local ret=$?
      eval "$(command styx off)"
      return $ret ;;
    *)
      command styx "$@" ;;
  esac
}
`

const zshInitTemplate = `# styx shell-init zsh
styx() {
  case "$1" in
    on)
      eval "$(command styx env --export)"
      command styx status ;;
    off)
      eval "$(command styx off)" ;;
    run)
      shift
      [ "$1" = "--" ] && shift
      eval "$(command styx env --export)"
      "$@"
      local ret=$?
      eval "$(command styx off)"
      return $ret ;;
    *)
      command styx "$@" ;;
  esac
}
`

const fishInitTemplate = `# styx shell-init fish
function styx
    switch $argv[1]
        case on
            command styx env --export-fish | source
            command styx status
        case off
            command styx off --fish | source
        case run
            set -e argv[1]
            if test "$argv[1]" = "--"
                set -e argv[1]
            end
            command styx env --export-fish | source
            $argv
            set -l ret $status
            command styx off --fish | source
            return $ret
        case '*'
            command styx $argv
    end
end
`

func ShellInit(shellName string) (string, error) {
	switch strings.ToLower(shellName) {
	case "bash":
		return bashInitTemplate, nil
	case "zsh":
		return zshInitTemplate, nil
	case "fish":
		return fishInitTemplate, nil
	default:
		return "", fmt.Errorf("unsupported shell %q (supported: bash, zsh, fish)", shellName)
	}
}
