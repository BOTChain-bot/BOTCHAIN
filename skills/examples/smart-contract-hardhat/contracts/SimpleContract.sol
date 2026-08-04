// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

contract SimpleContract {
    string private message;
    address public owner;

    event MessageUpdated(string newMessage, address indexed author);

    constructor() {
        owner = msg.sender;
        message = "Hello, BOT Chain!";
    }

    function getMessage() external view returns (string memory) {
        return message;
    }

    function setMessage(string calldata newMessage) external {
        require(msg.sender == owner, "Only owner can edit the message");
        message = newMessage;
        emit MessageUpdated(newMessage, msg.sender);
    }
}
