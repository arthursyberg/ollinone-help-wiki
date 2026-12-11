import React from 'react';
import {Text, View} from 'react-native';
import {sharedStyles} from '../theme';

export function ContentsScreen() {
  return (
    <View style={sharedStyles.container}>
      <Text style={sharedStyles.title}>Contents</Text>
      <Text style={sharedStyles.body}>
        Your Saved Copy of Help Pages will appear here.
      </Text>
    </View>
  );
}
