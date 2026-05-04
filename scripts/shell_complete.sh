#!/usr/bin/env bash
# Shell completion script for blood-bank-queue
# Install: source this file or copy to /etc/bash_completion.d/

BloodBankQueueCompletion() {
    local current_word previous_word
    COMPREPLY=()
    current_word="${COMP_WORDS[COMP_CWORD]}"
    previous_word="${COMP_WORDS[COMP_CWORD-1]}"

    # Main commands
    local commands="simulate inventory buffer report sensitivity data version help"

    # Subcommands for inventory
    local inventory_subcommands="add consume list expire"

    # Subcommands for data
    local data_subcommands="generate validate stats"

    # Global flags
    local global_flags="--arrival-rate --service-rate --servers --validity-days --safety-factor --service-level --monte-carlo-runs --log-level --output --visual --progress --config --help"

    # Check if we need subcommand completion
    if [[ ${COMP_CWORD} -eq 1 ]]; then
        COMPREPLY=($(compgen -W "${commands}" -- "${current_word}"))
        return 0
    fi

    # Complete subcommands based on parent command
    case "${previous_word}" in
        inventory)
            COMPREPLY=($(compgen -W "${inventory_subcommands}" -- "${current_word}"))
            return 0
            ;;
        data)
            COMPREPLY=($(compgen -W "${data_subcommands}" -- "${current_word}"))
            return 0
            ;;
        simulate)
            COMPREPLY=($(compgen -W "--arrival-rate --service-rate --servers --hours --output --help" -- "${current_word}"))
            return 0
            ;;
        buffer)
            COMPREPLY=($(compgen -W "--lambda --mu --servers --inventory-file --output --progress --help" -- "${current_word}"))
            return 0
            ;;
        sensitivity)
            COMPREPLY=($(compgen -W "--lambda-min --lambda-max --mu --servers --servers-max --output --progress --help" -- "${current_word}"))
            return 0
            ;;
        report)
            COMPREPLY=($(compgen -W "--input-dir --output-file --format --help" -- "${current_word}"))
            return 0
            ;;
        *)
            # Complete global flags or subcommands
            if [[ "${current_word}" == -* ]]; then
                COMPREPLY=($(compgen -W "${global_flags}" -- "${current_word}"))
            fi
            return 0
            ;;
    esac
}

# Register completion function
complete -F BloodBankQueueCompletion blood-bank-queue