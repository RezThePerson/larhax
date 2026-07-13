# Larhax

**The Core Idea**
Larhax is a physical passport/wallet containing an NFC tag that serves as proof for the events and hackathons you attend. Everything is backed up on the Aptos blockchain, ensuring your attendance record is permanent and impossible to fake.

It is also a neat place to store all the stickers you collect along the way!

**How It Actually Works**

1. **Your Wallet:**
You carry your wallet with you. The wallet's NFC tag contains an Aptos object that uses the SUN protocol. This object is "soulbound" to the tag (as well as to a single identifier of yours, such as your first name), which simply means it is permanently yours—you cannot sell it or give it away.
2. **Getting Stamped at the Door:**
Every event or hackathon has its own official account on the network. When you show up, the organizers scan your NFC tag with their phone. They use their official account to drop a digital "stamp" (a sub-object containing the event's details) into your wallet to prove you were there. They then lock this stamp so it can never be transferred out of your wallet.
3. **Proving Your Experience:**
A public website allows anyone to view your wallet and see the collection of events you have attended. If someone thinks you are lying about going to a specific hackathon, they can check the stamp and verify it using the event's actual account address.