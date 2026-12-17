package main

import (
	"fmt"
	"strings"
)

// printCompletion writes a shell completion script to stdout.
func printCompletion(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: postboy completion <bash|zsh|fish|powershell>")
	}
	script, ok := completionScripts[strings.ToLower(args[0])]
	if !ok {
		return fmt.Errorf("unsupported shell %q (choose bash, zsh, fish or powershell)", args[0])
	}
	fmt.Print(script)
	return nil
}

var completionScripts = map[string]string{
	"bash": `_postboy_completions() {
    local cur="${COMP_WORDS[COMP_CWORD]}"
    local commands="run config import completion help version"
    local flags="--data-dir --demo --version --help --env --continue --verbose"
    if [[ ${COMP_WORDS[1]} == config && ${COMP_CWORD} -eq 2 ]]; then
        COMPREPLY=( $(compgen -W "validate" -- "${cur}") )
    elif [[ ${COMP_CWORD} -eq 1 ]]; then
        COMPREPLY=( $(compgen -W "${commands} ${flags}" -- "${cur}") )
    else
        COMPREPLY=( $(compgen -W "${flags}" -- "${cur}") )
    fi
}
complete -F _postboy_completions postboy
`,
	"zsh": `#compdef postboy
_arguments -C \
  '1: :((run config import completion help version))' \
  '*:: :->args'

case $state in
  args)
    case $words[1] in
      run)
        _arguments \
          '--data-dir=-[config directory]:dir:_files -/' \
          '--env=-[environment name]:name:' \
          '--continue[keep running after a failure]' \
          '--verbose[print more details]'
        ;;
      config) _arguments '2: :((validate))' ;;
      import) _files ;;
      completion) _arguments '1: :((bash zsh fish powershell))' ;;
    esac
    ;;
esac
`,
	"fish": `complete -c postboy -f
complete -c postboy -n '__fish_use_subcommand' -a run -d 'Execute a saved collection'
complete -c postboy -n '__fish_use_subcommand' -a config -d 'Inspect and validate configuration'
complete -c postboy -n '__fish_seen_subcommand_from config' -a validate -d 'Check config.json and collections.json'
complete -c postboy -n '__fish_use_subcommand' -a import -d 'Import a Postman v2.1 collection'
complete -c postboy -n '__fish_use_subcommand' -a completion -d 'Print a shell completion script'
complete -c postboy -n '__fish_use_subcommand' -a help -d 'Show help'
complete -c postboy -n '__fish_use_subcommand' -a version -d 'Print version'
complete -c postboy -l data-dir -r -d 'Config/history directory'
complete -c postboy -l demo -d 'Demo mode (TUI only)'
complete -c postboy -l version -d 'Print version'
complete -c postboy -l help -d 'Show help'
complete -c postboy -n '__fish_seen_subcommand_from run' -l env -r -d 'Environment name'
complete -c postboy -n '__fish_seen_subcommand_from run' -l continue -d 'Keep running after a failure'
complete -c postboy -n '__fish_seen_subcommand_from run' -l verbose -d 'Print more details'
complete -c postboy -n '__fish_seen_subcommand_from completion' -a 'bash zsh fish powershell'
`,
	"powershell": `Register-ArgumentCompleter -Native -CommandName postboy -ScriptBlock {
    param($wordToComplete, $commandAst, $cursorPosition)
    $commands = @('run', 'config', 'import', 'completion', 'help', 'version', 'validate')
    $flags = @('--data-dir', '--demo', '--version', '--help', '--env', '--continue', '--verbose')
    ($commands + $flags) |
        Where-Object { $_ -like "$wordToComplete*" } |
        ForEach-Object {
            [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
        }
}
`,
}
