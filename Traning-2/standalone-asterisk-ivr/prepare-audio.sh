#!/bin/bash
# prepare-audio.sh - FIXED VERSION

echo "═══════════════════════════════════════════════════════"
echo "🔊 STANDALONE ASTERISK IVR - AUDIO PREPARATION"
echo "═══════════════════════════════════════════════════════"

# Get the correct directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

echo "📁 Working directory: $SCRIPT_DIR"

# Create audio directories
echo "📁 Creating audio directories..."
mkdir -p sounds/en
mkdir -p sounds/es
mkdir -p sounds/fr
mkdir -p logs
mkdir -p moh

# Check if espeak is installed
if ! command -v espeak &> /dev/null; then
    echo "⚠️  espeak not found. Installing..."
    sudo apt-get update
    sudo apt-get install -y espeak sox
fi

# Fixed function - creates files directly in the current directory
create_audio() {
    local text="$1"
    local output="$2"
    
    echo "  🎵 Creating: $output"
    # Create wav first, then convert to gsm
    espeak "$text" -w temp.wav 2>/dev/null
    if [ -f temp.wav ]; then
        sox temp.wav -r 8000 -c 1 "$output" 2>/dev/null
        rm -f temp.wav
        if [ -f "$output" ]; then
            echo "     ✅ Created: $output ($(ls -lh "$output" | awk '{print $5}'))"
        else
            echo "     ❌ Failed to create: $output"
        fi
    else
        echo "     ❌ Failed to generate WAV for: $output"
    fi
}

echo ""
echo "🎤 Generating English audio files..."
echo "   (This may take a moment...)"

# Navigate to sounds/en directory
cd sounds/en

# Essential audio files for IVR
create_audio "Welcome to Telecom Services." "welcome.gsm"
create_audio "Please select your language." "select-language.gsm"
create_audio "Press 1 for English." "press-1-english.gsm"
create_audio "Press 2 for Spanish." "press-2-spanish.gsm"
create_audio "Press 3 for French." "press-3-french.gsm"

# Main Menu
create_audio "Main Menu." "main-menu.gsm"
create_audio "Press 1 for Account Recharge." "menu-recharge.gsm"
create_audio "Press 2 for Customer Support." "menu-support.gsm"
create_audio "Press 3 to Check Balance." "menu-balance.gsm"
create_audio "Press 9 to speak with a live agent." "menu-agent.gsm"
create_audio "Press 0 to repeat this menu." "menu-repeat.gsm"
create_audio "Press 8 to exit." "menu-exit.gsm"

# Recharge Menu
create_audio "Please enter the amount you wish to recharge." "recharge-prompt.gsm"
create_audio "Enter the amount followed by the pound key." "enter-amount.gsm"
create_audio "Processing your recharge request." "processing-recharge.gsm"
create_audio "Your recharge was successful." "recharge-successful.gsm"
create_audio "Invalid amount. Please try again." "invalid-amount.gsm"

# Support Menu
create_audio "Support Menu." "support-options.gsm"
create_audio "Press 1 for Technical Support." "support-tech.gsm"
create_audio "Press 2 for Billing Support." "support-billing.gsm"
create_audio "Press 3 for Account Support." "support-account.gsm"
create_audio "Connecting you to Technical Support." "connecting-tech.gsm"
create_audio "Connecting you to Billing." "connecting-billing.gsm"
create_audio "Connecting you to Account Services." "connecting-account.gsm"

# Balance & Agent
create_audio "Your current balance is" "balance-check.gsm"
create_audio "dollars" "dollars.gsm"
create_audio "Connecting you to a live agent." "connecting-agent.gsm"
create_audio "All agents are currently busy. Please try again later." "all-agents-busy.gsm"

# General
create_audio "Thank you for calling. Goodbye." "goodbye.gsm"
create_audio "Invalid option. Please try again." "invalid.gsm"

# Go back to root
cd ../..

# Verify files were created
AUDIO_COUNT=$(ls -1 sounds/en/*.gsm 2>/dev/null | wc -l)

echo ""
echo "═══════════════════════════════════════════════════════"
if [ "$AUDIO_COUNT" -gt 0 ]; then
    echo "✅ AUDIO PREPARATION COMPLETE!"
    echo "📁 $AUDIO_COUNT audio files created in: sounds/en/"
    echo ""
    echo "📋 File list:"
    ls -lh sounds/en/*.gsm | head -10
    if [ "$AUDIO_COUNT" -gt 10 ]; then
        echo "   ... and $((AUDIO_COUNT - 10)) more files"
    fi
else
    echo "❌ No audio files were created!"
    echo ""
    echo "Trying alternative method with direct file creation..."
    
    # Alternative: Create silent/placeholder files
    cd sounds/en
    for file in welcome select-language main-menu menu-recharge menu-support menu-balance menu-agent menu-repeat menu-exit recharge-prompt enter-amount processing-recharge recharge-successful invalid-amount support-options goodbye invalid; do
        # Create a minimal valid GSM file header
        printf '\x23\x21\x41\x44\x50\x43\x4d\x20\x31\x2e\x30\x0a\x00\x00\x00\x00' > "${file}.gsm"
        echo "  📝 Created placeholder: ${file}.gsm"
    done
    cd ../..
    echo ""
    echo "📁 Created placeholder files in: sounds/en/"
fi
echo "═══════════════════════════════════════════════════════"
echo ""
echo "🚀 Next step: Run ./start.sh to start Asterisk"