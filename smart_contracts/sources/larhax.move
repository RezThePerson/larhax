/// Larhax — On-chain passport stamping module.
///
/// Each physical NFC wallet maps to a named on-chain object (Wallet).
/// Event organizers issue permanent Stamp sub-objects into a Wallet to
/// prove the holder attended their event. Both wallets and stamps are
/// soulbound — they cannot be transferred once created.
module larhax::larhax {
    use std::signer;
    use std::string::String;
    use aptos_framework::object;
    use aptos_framework::timestamp;

    // ---------------------------------------------------------------
    // Error codes
    // ---------------------------------------------------------------

    /// Returned when attempting to stamp a wallet that does not exist.
    const E_WALLET_NOT_FOUND: u64 = 1;

    // ---------------------------------------------------------------
    // Seeds
    // ---------------------------------------------------------------

    /// Deterministic seed used to derive each user's wallet object address.
    /// One wallet per account — address is always computable as:
    ///   object::create_object_address(&owner_addr, WALLET_SEED)
    const WALLET_SEED: vector<u8> = b"larhax_wallet";

    // ---------------------------------------------------------------
    // Resources
    // ---------------------------------------------------------------

    /// Stored inside the soulbound wallet object.
    struct Wallet has key {
        /// Human-readable identifier bound to this passport (e.g. first name).
        name: String,
    }

    /// Stored inside each soulbound stamp sub-object owned by a Wallet.
    struct Stamp has key {
        /// Name of the event / hackathon.
        event_name: String,
        /// Address of the organizer account that issued this stamp.
        organizer: address,
        /// Unix timestamp (seconds) at the moment of stamping.
        timestamp_secs: u64,
    }

    // ---------------------------------------------------------------
    // Entry functions
    // ---------------------------------------------------------------

    /// Initialises a soulbound wallet object for the caller.
    /// Called once when a new physical NFC tag is set up.
    ///
    /// The wallet object's address is deterministic:
    ///   object::create_object_address(&signer::address_of(owner), b"larhax_wallet")
    public entry fun create_wallet(owner: &signer, name: String) {
        let constructor_ref = object::create_named_object(owner, WALLET_SEED);

        // Make the wallet soulbound — disable all ungated transfers.
        let transfer_ref = object::generate_transfer_ref(&constructor_ref);
        object::disable_ungated_transfer(&transfer_ref);

        let object_signer = object::generate_signer(&constructor_ref);
        move_to(&object_signer, Wallet { name });
    }

    /// Issues a permanent stamp into an existing wallet.
    /// Called by the event organizer when they scan an attendee's NFC tag.
    ///
    /// * `organizer`   — the signing event account (proves legitimacy of the stamp).
    /// * `wallet_addr` — address of the target Wallet object (read from the NFC tag).
    /// * `event_name`  — human-readable event name to embed in the stamp.
    public entry fun stamp(
        organizer: &signer,
        wallet_addr: address,
        event_name: String,
    ) {
        // Ensure the target wallet actually exists on-chain.
        assert!(exists<Wallet>(wallet_addr), E_WALLET_NOT_FOUND);

        // Create a new object whose owner is the wallet object itself.
        // This makes the stamp discoverable by enumerating objects owned by the wallet.
        let stamp_constructor = object::create_object(wallet_addr);

        // Make the stamp soulbound — it can never leave the wallet.
        let transfer_ref = object::generate_transfer_ref(&stamp_constructor);
        object::disable_ungated_transfer(&transfer_ref);

        let stamp_signer = object::generate_signer(&stamp_constructor);
        move_to(&stamp_signer, Stamp {
            event_name,
            organizer: signer::address_of(organizer),
            timestamp_secs: timestamp::now_seconds(),
        });
    }
}
